package ledger

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
)

const TrashDays = 30

type DeletedBudget struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	RestorableUntil string `json:"restorable_until"`
}

func trashCutoff() string {
	return time.Now().UTC().AddDate(0, 0, -TrashDays).Format(time.RFC3339)
}

func DeleteBudget(ctx context.Context, userID, id int64, typedName string) (*Budget, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*Budget, error) {
		budget, err := GetBudget(ctx, userID, id)
		if err != nil {
			return nil, err
		}
		if budget.Access != AccessOwner {
			return nil, ErrNotFound
		}
		if strings.TrimSpace(typedName) != budget.Name {
			return nil, fmt.Errorf("type the budget's name exactly to delete it")
		}
		_, err = db.From(ctx).ExecContext(ctx, `UPDATE budgets SET deleted_at = ? WHERE id = ?`, now(), id)
		return budget, err
	})
}

func ListDeletedBudgets(ctx context.Context, userID int64) ([]DeletedBudget, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT id, name, deleted_at FROM budgets WHERE user_id = ? AND deleted_at > ? ORDER BY deleted_at DESC, id DESC`, userID, trashCutoff())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DeletedBudget{}
	for rows.Next() {
		var b DeletedBudget
		var deletedAt string
		if err := rows.Scan(&b.ID, &b.Name, &deletedAt); err != nil {
			return nil, err
		}
		deleted, err := time.Parse(time.RFC3339, deletedAt)
		if err != nil {
			return nil, err
		}
		b.RestorableUntil = deleted.AddDate(0, 0, TrashDays).In(laPaz()).Format("2006-01-02")
		out = append(out, b)
	}
	return out, rows.Err()
}

func RestoreBudget(ctx context.Context, userID, id int64) (*Budget, error) {
	res, err := db.From(ctx).ExecContext(ctx,
		`UPDATE budgets SET deleted_at = NULL WHERE id = ? AND user_id = ? AND deleted_at > ?`, id, userID, trashCutoff())
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return GetBudget(ctx, userID, id)
}

func EraseExpiredBudgets(ctx context.Context) error {
	cutoff := trashCutoff()
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, table := range []string{
			"agent_tokens", "budget_invitations", "budget_members",
			"year_plan_items", "year_plan_incomes", "year_plans",
			"drafts", "assignments", "transactions", "categories", "category_groups", "accounts",
		} {
			if _, err := db.From(ctx).ExecContext(ctx,
				`DELETE FROM `+table+` WHERE budget_id IN (SELECT id FROM budgets WHERE deleted_at <= ?)`, cutoff); err != nil {
				return err
			}
		}
		_, err := db.From(ctx).ExecContext(ctx, `DELETE FROM budgets WHERE deleted_at <= ?`, cutoff)
		return err
	})
}
