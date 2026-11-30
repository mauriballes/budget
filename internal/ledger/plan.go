package ledger

import (
	"database/sql"
	"fmt"

	"github.com/mauriballes/budget/internal/money"
)

type Plan struct {
	Month         string          `json:"month"`
	ReadyToAssign []money.Balance `json:"ready_to_assign"`
	Groups        []Group         `json:"groups"`
}

func (s *Store) Plan(userID int64, month string) (*Plan, error) {
	if !validMonth(month) {
		return nil, fmt.Errorf("month must be YYYY-MM")
	}
	groups, err := s.groups(userID)
	if err != nil {
		return nil, err
	}
	rta := map[string]int64{"BOB": 0, "USD": 0}
	if err := s.rtaInto(userID, rta); err != nil {
		return nil, err
	}
	for gi := range groups {
		for ci := range groups[gi].Categories {
			c := &groups[gi].Categories[ci]
			c.Assigned, err = s.assignedInMonth(userID, c.ID, month)
			if err != nil {
				return nil, err
			}
			c.Activity, err = s.activityInMonth(userID, c.ID, month)
			if err != nil {
				return nil, err
			}
			c.Available, err = s.categoryAvailable(userID, c.ID, month)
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

func (s *Store) groups(userID int64) ([]Group, error) {
	rows, err := s.db().Query(`SELECT id, name FROM category_groups WHERE user_id = ? ORDER BY sort, id`, userID)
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
	cats, err := s.ListCategories(userID)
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

func (s *Store) rtaInto(userID int64, rta map[string]int64) error {
	rows, err := s.db().Query(
		`SELECT currency, COALESCE(SUM(amount), 0) FROM transactions
		 WHERE user_id = ? AND category_id IS NULL AND kind != 'transfer'
		 GROUP BY currency`, userID,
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
	rows2, err := s.db().Query(
		`SELECT c.currency, COALESCE(SUM(a.amount), 0)
		 FROM assignments a JOIN categories c ON c.id = a.category_id
		 WHERE a.user_id = ? GROUP BY c.currency`, userID,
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

func (s *Store) assignedInMonth(userID, categoryID int64, month string) (int64, error) {
	var n sql.NullInt64
	err := s.db().QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM assignments WHERE user_id = ? AND category_id = ? AND month = ?`,
		userID, categoryID, month,
	).Scan(&n)
	return n.Int64, err
}

func (s *Store) activityInMonth(userID, categoryID int64, month string) (int64, error) {
	var n sql.NullInt64
	err := s.db().QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM transactions
		 WHERE user_id = ? AND category_id = ? AND date >= ? AND date <= ?`,
		userID, categoryID, month+"-01", monthEnd(month),
	).Scan(&n)
	return n.Int64, err
}

func (s *Store) categoryAvailable(userID, categoryID int64, month string) (int64, error) {
	end := monthEnd(month)
	var assigned, activity sql.NullInt64
	if err := s.db().QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM assignments WHERE user_id = ? AND category_id = ? AND month <= ?`,
		userID, categoryID, month,
	).Scan(&assigned); err != nil {
		return 0, err
	}
	if err := s.db().QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = ? AND category_id = ? AND date <= ?`,
		userID, categoryID, end,
	).Scan(&activity); err != nil {
		return 0, err
	}
	return assigned.Int64 + activity.Int64, nil
}

// CategoryAvailable is a category's available at the end of month, as the plan shows it.
func (s *Store) CategoryAvailable(userID, categoryID int64, month string) (int64, error) {
	if _, err := s.GetCategory(userID, categoryID); err != nil {
		return 0, err
	}
	return s.categoryAvailable(userID, categoryID, month)
}

// ReadyToAssign is the user's unassigned money in one currency.
func (s *Store) ReadyToAssign(userID int64, currency string) (int64, error) {
	rta := map[string]int64{}
	if err := s.rtaInto(userID, rta); err != nil {
		return 0, err
	}
	return rta[currency], nil
}

// TopPayees returns, per category, the user's most frequent payees (or memos) on that
// category's transactions (at most n each). They show Jev how this user
// files spending, from this user's own history only.
func (s *Store) TopPayees(userID int64, n int) (map[int64][]string, error) {
	// The payee, or the memo when there is none (a confirmed agent note keeps its text there).
	rows, err := s.db().Query(
		`SELECT category_id, ex FROM (
		   SELECT category_id, date, COALESCE(NULLIF(TRIM(payee), ''), TRIM(memo)) AS ex FROM transactions
		   WHERE user_id = ? AND category_id IS NOT NULL AND kind != 'transfer'
		 ) WHERE ex != ''
		 GROUP BY category_id, ex ORDER BY category_id, COUNT(*) DESC, MAX(date) DESC`, userID,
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
