package ledger

import (
	"context"
	"database/sql"
	"fmt"

	"app/internal/money"

	"go.laravel.com/db"
)

type Plan struct {
	Month         string          `json:"month"`
	ReadyToAssign []money.Balance `json:"ready_to_assign"`
	Groups        []Group         `json:"groups"`
}

func MonthPlan(ctx context.Context, budgetID int64, month string) (*Plan, error) {
	if !validMonth(month) {
		return nil, fmt.Errorf("month must be YYYY-MM")
	}
	groups, err := groups(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	rta := map[string]int64{"BOB": 0, "USD": 0}
	if err := rtaInto(ctx, budgetID, rta); err != nil {
		return nil, err
	}
	for gi := range groups {
		for ci := range groups[gi].Categories {
			c := &groups[gi].Categories[ci]
			c.DueDate = dueDate(month, c.DueDay)
			c.Assigned, err = assignedInMonth(ctx, budgetID, c.ID, month)
			if err != nil {
				return nil, err
			}
			c.Activity, err = activityInMonth(ctx, budgetID, c.ID, month)
			if err != nil {
				return nil, err
			}
			c.Available, err = categoryAvailable(ctx, budgetID, c.ID, month)
			if err != nil {
				return nil, err
			}
			c.GoalProgress, err = goalProgress(ctx, budgetID, c, month)
			if err != nil {
				return nil, err
			}
		}
	}
	plan := &Plan{
		Month: month,
		ReadyToAssign: []money.Balance{
			{Currency: "BOB", Amount: rta["BOB"]},
			{Currency: "USD", Amount: rta["USD"]},
		},
		Groups: groups,
	}
	return plan, nil
}

func groups(ctx context.Context, budgetID int64) ([]Group, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `SELECT id, name FROM category_groups WHERE budget_id = ? ORDER BY sort, id`, budgetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var groups []Group
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		g.Categories = []Category{}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	cats, err := ListCategories(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	byID := map[int64]*Group{}
	for i := range groups {
		byID[groups[i].ID] = &groups[i]
	}
	for _, c := range cats {
		if g, ok := byID[c.GroupID]; ok {
			g.Categories = append(g.Categories, c)
		}
	}
	if groups == nil {
		groups = []Group{}
	}
	return groups, nil
}

func rtaInto(ctx context.Context, budgetID int64, rta map[string]int64) error {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT currency, COALESCE(SUM(amount), 0) FROM transactions
		 WHERE budget_id = ? AND category_id IS NULL AND kind != 'transfer'
		 GROUP BY currency`, budgetID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cur string
		var n int64
		if err := rows.Scan(&cur, &n); err != nil {
			return err
		}
		rta[cur] += n
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows2, err := db.From(ctx).QueryContext(ctx,
		`SELECT c.currency, COALESCE(SUM(a.amount), 0)
		 FROM assignments a JOIN categories c ON c.id = a.category_id
		 WHERE a.budget_id = ? GROUP BY c.currency`, budgetID,
	)
	if err != nil {
		return err
	}
	defer rows2.Close()
	for rows2.Next() {
		var cur string
		var n int64
		if err := rows2.Scan(&cur, &n); err != nil {
			return err
		}
		rta[cur] -= n
	}
	return rows2.Err()
}

func assignedInMonth(ctx context.Context, budgetID, categoryID int64, month string) (int64, error) {
	var n sql.NullInt64
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM assignments WHERE budget_id = ? AND category_id = ? AND month = ?`,
		budgetID, categoryID, month,
	).Scan(&n)
	return n.Int64, err
}

func assignedThrough(ctx context.Context, budgetID, categoryID int64, month string) (int64, error) {
	var n int64
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM assignments WHERE budget_id = ? AND category_id = ? AND month <= ?`,
		budgetID, categoryID, month,
	).Scan(&n)
	return n, err
}

func activityInMonth(ctx context.Context, budgetID, categoryID int64, month string) (int64, error) {
	var n sql.NullInt64
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM transactions
		 WHERE budget_id = ? AND category_id = ? AND date >= ? AND date <= ?`,
		budgetID, categoryID, month+"-01", monthEnd(month),
	).Scan(&n)
	return n.Int64, err
}

func categoryAvailable(ctx context.Context, budgetID, categoryID int64, month string) (int64, error) {
	end := monthEnd(month)
	assigned, err := assignedThrough(ctx, budgetID, categoryID, month)
	if err != nil {
		return 0, err
	}
	var activity sql.NullInt64
	if err := db.From(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE budget_id = ? AND category_id = ? AND date <= ?`,
		budgetID, categoryID, end,
	).Scan(&activity); err != nil {
		return 0, err
	}
	return assigned + activity.Int64, nil
}

func CategoryAvailable(ctx context.Context, budgetID, categoryID int64, month string) (int64, error) {
	if _, err := GetCategory(ctx, budgetID, categoryID); err != nil {
		return 0, err
	}
	return categoryAvailable(ctx, budgetID, categoryID, month)
}

func ReadyToAssign(ctx context.Context, budgetID int64, currency string) (int64, error) {
	rta := map[string]int64{}
	if err := rtaInto(ctx, budgetID, rta); err != nil {
		return 0, err
	}
	return rta[currency], nil
}

func TopPayees(ctx context.Context, budgetID int64, n int) (map[int64][]string, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT category_id, ex FROM (
		   SELECT category_id, date, COALESCE(NULLIF(TRIM(payee), ''), TRIM(memo)) AS ex FROM transactions
		   WHERE budget_id = ? AND category_id IS NOT NULL AND kind != 'transfer'
		 ) WHERE ex != ''
		 GROUP BY category_id, ex ORDER BY category_id, COUNT(*) DESC, MAX(date) DESC`, budgetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]string{}
	for rows.Next() {
		var id int64
		var payee string
		if err := rows.Scan(&id, &payee); err != nil {
			return nil, err
		}
		if len(out[id]) < n {
			out[id] = append(out[id], payee)
		}
	}
	return out, rows.Err()
}
