package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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

	Goal         int64         `json:"goal"`
	GoalDate     string        `json:"goal_date"`
	GoalProgress *GoalProgress `json:"goal_progress,omitempty"`
	goalStart    goalStart
}

type CategoryEdit struct {
	GroupID  int64
	Name     string
	Target   int64
	DueDay   int64
	Goal     int64
	GoalDate string
}

func CreateGroup(ctx context.Context, budgetID int64, name string) (*Group, error) {
	res, err := db.From(ctx).ExecContext(ctx, `INSERT INTO category_groups (budget_id, name, sort) VALUES (?, ?, 0)`, budgetID, name)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Group{ID: id, Name: name, Categories: []Category{}}, nil
}

func CreateCategory(ctx context.Context, budgetID, groupID int64, name, currency string) (*Category, error) {
	c, err := money.ParseCurrency(currency)
	if err != nil {
		return nil, err
	}
	var gid int64
	err = db.From(ctx).QueryRowContext(ctx, `SELECT id FROM category_groups WHERE id = ? AND budget_id = ?`, groupID, budgetID).Scan(&gid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	res, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO categories (budget_id, group_id, name, currency, sort) VALUES (?, ?, ?, ?, 0)`,
		budgetID, groupID, name, string(c),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Category{ID: id, GroupID: groupID, Name: name, Currency: string(c)}, nil
}

func GetCategory(ctx context.Context, budgetID, id int64) (*Category, error) {
	var c Category
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id, group_id, name, currency, hidden, target, due_day,
		 goal, goal_date, goal_start, goal_activity_before, goal_assigned_before FROM categories WHERE id = ? AND budget_id = ?`, id, budgetID,
	).Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency, &c.Hidden, &c.Target, &c.DueDay,
		&c.Goal, &c.GoalDate, &c.goalStart.month, &c.goalStart.activityBefore, &c.goalStart.assignedBefore)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func ListCategories(ctx context.Context, budgetID int64) ([]Category, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `SELECT id, group_id, name, currency, hidden, target, due_day,
		 goal, goal_date, goal_start, goal_activity_before, goal_assigned_before FROM categories WHERE budget_id = ? ORDER BY id`, budgetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.GroupID, &c.Name, &c.Currency, &c.Hidden, &c.Target, &c.DueDay,
			&c.Goal, &c.GoalDate, &c.goalStart.month, &c.goalStart.activityBefore, &c.goalStart.assignedBefore); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []Category{}
	}
	return out, rows.Err()
}

func Assign(ctx context.Context, budgetID, categoryID int64, month string, amount int64) error {
	if !validMonth(month) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if _, err := GetCategory(ctx, budgetID, categoryID); err != nil {
		return err
	}
	return insertAssignment(ctx, budgetID, categoryID, month, amount)
}

func insertAssignment(ctx context.Context, budgetID, categoryID int64, month string, amount int64) error {
	_, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO assignments (budget_id, category_id, month, amount, created_at) VALUES (?, ?, ?, ?, ?)`,
		budgetID, categoryID, month, amount, now(),
	)
	return err
}

func Cover(ctx context.Context, budgetID, fromID, toID int64, month string, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("cover amount must be positive")
	}
	if !validMonth(month) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if fromID == toID {
		return fmt.Errorf("cover needs two different categories")
	}
	from, err := GetCategory(ctx, budgetID, fromID)
	if err != nil {
		return err
	}
	to, err := GetCategory(ctx, budgetID, toID)
	if err != nil {
		return err
	}
	if from.Currency != to.Currency {
		return fmt.Errorf("cover must be same currency")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := insertAssignment(ctx, budgetID, fromID, month, -amount); err != nil {
			return err
		}
		return insertAssignment(ctx, budgetID, toID, month, amount)
	})
}

func RenameGroup(ctx context.Context, budgetID, groupID int64, name string) (*Group, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE category_groups SET name = ? WHERE id = ? AND budget_id = ?`, name, groupID, budgetID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return &Group{ID: groupID, Name: name, Categories: []Category{}}, nil
}

func UpdateCategory(ctx context.Context, budgetID, categoryID int64, edit CategoryEdit) (*Category, error) {
	edit.Name = strings.TrimSpace(edit.Name)
	if edit.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if edit.Target < 0 {
		return nil, fmt.Errorf("target can't be negative")
	}
	if edit.DueDay < 0 || edit.DueDay > 31 {
		return nil, fmt.Errorf("due day must be between 1 and 31")
	}
	if edit.DueDay > 0 && edit.Target == 0 {
		return nil, fmt.Errorf("a due day needs a monthly target")
	}
	c, err := GetCategory(ctx, budgetID, categoryID)
	if err != nil {
		return nil, err
	}
	today := time.Now().In(laPaz()).Format("2006-01-02")
	if err := validateGoal(c, edit, today); err != nil {
		return nil, err
	}
	var gid int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT id FROM category_groups WHERE id = ? AND budget_id = ?`, edit.GroupID, budgetID).Scan(&gid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	start := c.goalStart
	if edit.Goal == 0 {
		start = goalStart{}
	} else if c.Goal == 0 {
		if start, err = startGoal(ctx, budgetID, categoryID, today[:7]); err != nil {
			return nil, err
		}
	}
	if _, err := db.From(ctx).ExecContext(ctx,
		`UPDATE categories SET name = ?, group_id = ?, target = ?, due_day = ?,
		 goal = ?, goal_date = ?, goal_start = ?, goal_activity_before = ?, goal_assigned_before = ?
		 WHERE id = ? AND budget_id = ?`,
		edit.Name, edit.GroupID, edit.Target, edit.DueDay,
		edit.Goal, edit.GoalDate, start.month, start.activityBefore, start.assignedBefore,
		categoryID, budgetID,
	); err != nil {
		return nil, err
	}
	return GetCategory(ctx, budgetID, categoryID)
}

func SetCategoryHidden(ctx context.Context, budgetID, categoryID int64, hidden bool) error {
	res, err := db.From(ctx).ExecContext(ctx, `UPDATE categories SET hidden = ? WHERE id = ? AND budget_id = ?`, hidden, categoryID, budgetID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
