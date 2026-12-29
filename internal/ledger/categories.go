package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"app/internal/money"

	"go.laravel.com/db"
)

type Group struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Categories []Category `json:"categories"`
}

type Category struct {
	ID        int64  `json:"id"`
	GroupID   int64  `json:"group_id"`
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	Hidden    bool   `json:"hidden"`
	Target    int64  `json:"target"`
	DueDay    int64  `json:"due_day"`
	DueDate   string `json:"due_date,omitempty"`
	Assigned  int64  `json:"assigned"`
	Activity  int64  `json:"activity"`
	Available int64  `json:"available"`
}

func CreateGroup(ctx context.Context, userID int64, name string) (*Group, error) {
	res, err := db.From(ctx).ExecContext(ctx, `INSERT INTO category_groups (user_id, name, sort) VALUES (?, ?, 0)`, userID, name)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Group{ID: id, Name: name, Categories: []Category{}}, nil
}

func CreateCategory(ctx context.Context, userID, groupID int64, name, currency string) (*Category, error) {
	c, err := money.ParseCurrency(currency)
	if err != nil {
		return nil, err
	}
	var gid int64
	err = db.From(ctx).QueryRowContext(ctx, `SELECT id FROM category_groups WHERE id = ? AND user_id = ?`, groupID, userID).Scan(&gid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	res, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO categories (user_id, group_id, name, currency, sort) VALUES (?, ?, ?, ?, 0)`,
		userID, groupID, name, string(c),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Category{ID: id, GroupID: groupID, Name: name, Currency: string(c)}, nil
}

func GetCategory(ctx context.Context, userID, id int64) (*Category, error) {
	var c Category
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id, group_id, name, currency, hidden, target, due_day FROM categories WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency, &c.Hidden, &c.Target, &c.DueDay)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func ListCategories(ctx context.Context, userID int64) ([]Category, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `SELECT id, group_id, name, currency, hidden, target, due_day FROM categories WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency, &c.Hidden, &c.Target, &c.DueDay); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []Category{}
	}
	return out, rows.Err()
}

func Assign(ctx context.Context, userID, categoryID int64, month string, amount int64) error {
	if !validMonth(month) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if _, err := GetCategory(ctx, userID, categoryID); err != nil {
		return err
	}
	return insertAssignment(ctx, userID, categoryID, month, amount)
}

func insertAssignment(ctx context.Context, userID, categoryID int64, month string, amount int64) error {
	_, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO assignments (user_id, category_id, month, amount, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, categoryID, month, amount, now(),
	)
	return err
}

func Cover(ctx context.Context, userID, fromID, toID int64, month string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("cover amount must be positive")
	}
	if !validMonth(month) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if fromID == toID {
		return fmt.Errorf("cover needs two different categories")
	}
	from, err := GetCategory(ctx, userID, fromID)
	if err != nil {
		return err
	}
	to, err := GetCategory(ctx, userID, toID)
	if err != nil {
		return err
	}
	if from.Currency != to.Currency {
		return fmt.Errorf("cover must be same currency")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := insertAssignment(ctx, userID, fromID, month, -amount); err != nil {
			return err
		}
		return insertAssignment(ctx, userID, toID, month, amount)
	})
}

func RenameGroup(ctx context.Context, userID, groupID int64, name string) (*Group, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE category_groups SET name = ? WHERE id = ? AND user_id = ?`, name, groupID, userID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return &Group{ID: groupID, Name: name, Categories: []Category{}}, nil
}

func UpdateCategory(ctx context.Context, userID, categoryID, groupID int64, name string, target, dueDay int64) (*Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if target < 0 {
		return nil, fmt.Errorf("target can't be negative")
	}
	if dueDay < 0 || dueDay > 31 {
		return nil, fmt.Errorf("due day must be between 1 and 31")
	}
	if dueDay > 0 && target == 0 {
		return nil, fmt.Errorf("a due day needs a monthly target")
	}
	c, err := GetCategory(ctx, userID, categoryID)
	if err != nil {
		return nil, err
	}
	var gid int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT id FROM category_groups WHERE id = ? AND user_id = ?`, groupID, userID).Scan(&gid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if _, err := db.From(ctx).ExecContext(ctx,
		`UPDATE categories SET name = ?, group_id = ?, target = ?, due_day = ? WHERE id = ? AND user_id = ?`, name, groupID, target, dueDay, categoryID, userID,
	); err != nil {
		return nil, err
	}
	c.Name, c.GroupID, c.Target, c.DueDay = name, groupID, target, dueDay
	return c, nil
}

func SetCategoryHidden(ctx context.Context, userID, categoryID int64, hidden bool) error {
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE categories SET hidden = ? WHERE id = ? AND user_id = ?`, hidden, categoryID, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
