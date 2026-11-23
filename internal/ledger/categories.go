package ledger

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mauriballes/budget/internal/money"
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
	Assigned  int64  `json:"assigned"`
	Activity  int64  `json:"activity"`
	Available int64  `json:"available"`
}

func (s *Store) CreateGroup(userID int64, name string) (*Group, error) {
	res, err := s.DB.Exec(`INSERT INTO category_groups (user_id, name, sort) VALUES (?, ?, 0)`, userID, name)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Group{ID: id, Name: name, Categories: []Category{}}, nil
}

func (s *Store) CreateCategory(userID, groupID int64, name, currency string) (*Category, error) {
	c, err := money.ParseCurrency(currency)
	if err != nil {
		return nil, err
	}
	var gid int64
	err = s.DB.QueryRow(`SELECT id FROM category_groups WHERE id = ? AND user_id = ?`, groupID, userID).Scan(&gid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	res, err := s.DB.Exec(
		`INSERT INTO categories (user_id, group_id, name, currency, sort) VALUES (?, ?, ?, ?, 0)`,
		userID, groupID, name, string(c),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Category{ID: id, GroupID: groupID, Name: name, Currency: string(c)}, nil
}

func (s *Store) GetCategory(userID, id int64) (*Category, error) {
	var c Category
	err := s.DB.QueryRow(
		`SELECT id, group_id, name, currency, hidden FROM categories WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency, &c.Hidden)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListCategories(userID int64) ([]Category, error) {
	rows, err := s.DB.Query(`SELECT id, group_id, name, currency, hidden FROM categories WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency, &c.Hidden); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []Category{}
	}
	return out, rows.Err()
}

func (s *Store) Assign(userID, categoryID int64, month string, amount int64) error {
	if !validMonth(month) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if _, err := s.GetCategory(userID, categoryID); err != nil {
		return err
	}
	return insertAssignment(s.DB, userID, categoryID, month, amount)
}

func insertAssignment(db interface {
	Exec(string, ...any) (sql.Result, error)
}, userID, categoryID int64, month string, amount int64) error {
	_, err := db.Exec(
		`INSERT INTO assignments (user_id, category_id, month, amount, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, categoryID, month, amount, now(),
	)
	return err
}

// Cover moves amount of this month's assignment from one category to another
// of the same currency. Both rows land in one database transaction.
func (s *Store) Cover(userID, fromID, toID int64, month string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("cover amount must be positive")
	}
	if !validMonth(month) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if fromID == toID {
		return fmt.Errorf("cover needs two different categories")
	}
	from, err := s.GetCategory(userID, fromID)
	if err != nil {
		return err
	}
	to, err := s.GetCategory(userID, toID)
	if err != nil {
		return err
	}
	if from.Currency != to.Currency {
		return fmt.Errorf("cover must be same currency")
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := insertAssignment(tx, userID, fromID, month, -amount); err != nil {
		return err
	}
	if err := insertAssignment(tx, userID, toID, month, amount); err != nil {
		return err
	}
	return tx.Commit()
}

// RenameGroup changes a group's name.
func (s *Store) RenameGroup(userID, groupID int64, name string) (*Group, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	res, err := s.DB.Exec(`UPDATE category_groups SET name = ? WHERE id = ? AND user_id = ?`, name, groupID, userID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return &Group{ID: groupID, Name: name, Categories: []Category{}}, nil
}

// UpdateCategory renames a category and moves it to another of the user's groups.
// Its currency never changes: its money and transactions stay in that currency.
func (s *Store) UpdateCategory(userID, categoryID, groupID int64, name string) (*Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	c, err := s.GetCategory(userID, categoryID)
	if err != nil {
		return nil, err
	}
	var gid int64
	if err := s.DB.QueryRow(`SELECT id FROM category_groups WHERE id = ? AND user_id = ?`, groupID, userID).Scan(&gid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if _, err := s.DB.Exec(
		`UPDATE categories SET name = ?, group_id = ? WHERE id = ? AND user_id = ?`, name, groupID, categoryID, userID,
	); err != nil {
		return nil, err
	}
	c.Name, c.GroupID = name, groupID
	return c, nil
}

// SetCategoryHidden hides or unhides a category. Hiding only changes what is
// shown and offered; the category's money and history stay.
func (s *Store) SetCategoryHidden(userID, categoryID int64, hidden bool) error {
	res, err := s.DB.Exec(`UPDATE categories SET hidden = ? WHERE id = ? AND user_id = ?`, hidden, categoryID, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
