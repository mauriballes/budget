package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
)

const (
	AccessOwner = "owner"
	AccessEdit  = "edit"
	AccessView  = "view"
)

type Budget struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Access     string `json:"access"`
	OwnerEmail string `json:"owner_email"`
}

func (b *Budget) CanEdit() bool {
	return b.Access == AccessOwner || b.Access == AccessEdit
}

func CreateBudget(ctx context.Context, userID int64, name string) (*Budget, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	res, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO budgets (id, user_id, name, created_at)
		 SELECT MAX(COALESCE(MAX(id), 0) + 1, ?), ?, ?, ? FROM budgets`, time.Now().UnixMilli(), userID, name, now())
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return GetBudget(ctx, userID, id)
}

func ListBudgets(ctx context.Context, userID int64) ([]Budget, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT b.id, b.name, CASE WHEN b.user_id = ? THEN 'owner' ELSE m.access END, u.email
		 FROM budgets b JOIN users u ON u.id = b.user_id
		 LEFT JOIN budget_members m ON m.budget_id = b.id AND m.user_id = ?
		 WHERE b.deleted_at IS NULL AND (b.user_id = ? OR m.user_id IS NOT NULL)
		 ORDER BY b.user_id != ?, b.id`, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Budget{}
	for rows.Next() {
		var b Budget
		if err := rows.Scan(&b.ID, &b.Name, &b.Access, &b.OwnerEmail); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func GetBudget(ctx context.Context, userID, id int64) (*Budget, error) {
	var b Budget
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT b.id, b.name, CASE WHEN b.user_id = ? THEN 'owner' ELSE m.access END, u.email
		 FROM budgets b JOIN users u ON u.id = b.user_id
		 LEFT JOIN budget_members m ON m.budget_id = b.id AND m.user_id = ?
		 WHERE b.id = ? AND b.deleted_at IS NULL AND (b.user_id = ? OR m.user_id IS NOT NULL)`, userID, userID, id, userID,
	).Scan(&b.ID, &b.Name, &b.Access, &b.OwnerEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &b, err
}

func FirstBudget(ctx context.Context, userID int64) (*Budget, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*Budget, error) {
		budgets, err := ListBudgets(ctx, userID)
		if err != nil {
			return nil, err
		}
		if len(budgets) > 0 {
			return &budgets[0], nil
		}
		return CreateBudget(ctx, userID, "My budget")
	})
}

func RenameBudget(ctx context.Context, userID, id int64, name string) (*Budget, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE budgets SET name = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, name, id, userID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return GetBudget(ctx, userID, id)
}
