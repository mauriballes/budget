package ledger

import (
	"database/sql"
	"errors"
	"fmt"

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
		`SELECT id, group_id, name, currency FROM categories WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListCategories(userID int64) ([]Category, error) {
	rows, err := s.DB.Query(`SELECT id, group_id, name, currency FROM categories WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency); err != nil {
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
	_, err := s.DB.Exec(
		`INSERT INTO assignments (user_id, category_id, month, amount, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, categoryID, month, amount, now(),
	)
	return err
}

func (s *Store) Cover(userID, fromID, toID int64, month string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("cover amount must be positive")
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
	if err := s.Assign(userID, fromID, month, -amount); err != nil {
		return err
	}
	return s.Assign(userID, toID, month, amount)
}
