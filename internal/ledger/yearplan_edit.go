package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/internal/money"
)

var errNegativeYearMoney = errors.New("income and starting money can't be negative")

type YearItemEdit struct {
	CategoryID *int64
	Name       string
	Kind       string
	Amount     int64
	StartMonth string
	EndMonth   string
}

func CreateYearPlan(ctx context.Context, budgetID int64, currency string, monthlyIncome, startingMoney int64) error {
	cur, err := money.ParseCurrency(currency)
	if err != nil {
		return err
	}
	if monthlyIncome < 0 || startingMoney < 0 {
		return errNegativeYearMoney
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := GetYearPlan(ctx, budgetID, string(cur))
		if err == nil {
			return fmt.Errorf("this budget already has a %s year plan", cur)
		}
		if !errors.Is(err, ErrNotFound) {
			return err
		}
		month := time.Now().In(laPaz()).Format("2006-01")
		start := addMonths(month, 1)
		res, err := db.From(ctx).ExecContext(ctx,
			`INSERT INTO year_plans (budget_id, currency, start_month, starting_money, monthly_income, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
			budgetID, string(cur), start, startingMoney, monthlyIncome, now())
		if err != nil {
			return err
		}
		planID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		return copyBudgetIntoYearPlan(ctx, budgetID, planID, string(cur), month, start)
	})
}

func copyBudgetIntoYearPlan(ctx context.Context, budgetID, planID int64, currency, month, start string) error {
	groups, err := groups(ctx, budgetID)
	if err != nil {
		return err
	}
	for _, group := range groups {
		for _, c := range group.Categories {
			if c.Hidden || c.Currency != currency {
				continue
			}
			item := YearItemEdit{CategoryID: &c.ID, Kind: YearItemMonthly, Amount: c.Target}
			if c.Goal > 0 {
				progress, err := goalProgress(ctx, budgetID, &c, month)
				if err != nil {
					return err
				}
				item = YearItemEdit{CategoryID: &c.ID, Kind: YearItemTotal, Amount: c.Goal, StartMonth: start, EndMonth: addMonths(start, yearPlanMonths-1)}
				if progress != nil {
					item.Amount = progress.ToGo
				}
				if c.GoalDate != "" {
					item.EndMonth = max(c.GoalDate[:7], start)
				}
			}
			if item.Amount == 0 {
				continue
			}
			if err := insertYearItem(ctx, budgetID, planID, item); err != nil {
				return err
			}
		}
	}
	return nil
}

func UpdateYearPlanStart(ctx context.Context, budgetID, planID int64, startMonth string, startingMoney int64) error {
	if !validMonth(startMonth) {
		return fmt.Errorf("month must be YYYY-MM")
	}
	if startingMoney < 0 {
		return errNegativeYearMoney
	}
	return changeOne(db.From(ctx).ExecContext(ctx,
		`UPDATE year_plans SET start_month = ?, starting_money = ? WHERE id = ? AND budget_id = ?`, startMonth, startingMoney, planID, budgetID))
}

func UpdateYearPlanIncome(ctx context.Context, budgetID, planID, monthlyIncome int64, months map[string]*int64) error {
	if monthlyIncome < 0 {
		return errNegativeYearMoney
	}
	for month, amount := range months {
		if !validMonth(month) {
			return fmt.Errorf("month must be YYYY-MM")
		}
		if amount != nil && *amount < 0 {
			return errNegativeYearMoney
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := changeOne(db.From(ctx).ExecContext(ctx,
			`UPDATE year_plans SET monthly_income = ? WHERE id = ? AND budget_id = ?`, monthlyIncome, planID, budgetID)); err != nil {
			return err
		}
		for month, amount := range months {
			if _, err := db.From(ctx).ExecContext(ctx,
				`DELETE FROM year_plan_incomes WHERE year_plan_id = ? AND budget_id = ? AND month = ?`, planID, budgetID, month); err != nil {
				return err
			}
			if amount == nil {
				continue
			}
			if _, err := db.From(ctx).ExecContext(ctx,
				`INSERT INTO year_plan_incomes (budget_id, year_plan_id, month, amount) VALUES (?, ?, ?, ?)`, budgetID, planID, month, *amount); err != nil {
				return err
			}
		}
		return nil
	})
}

func DeleteYearPlan(ctx context.Context, budgetID, planID int64) (currency string, err error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (string, error) {
		for _, table := range []string{"year_plan_incomes", "year_plan_items"} {
			if _, err := db.From(ctx).ExecContext(ctx,
				`DELETE FROM `+table+` WHERE year_plan_id = ? AND budget_id = ?`, planID, budgetID); err != nil {
				return "", err
			}
		}
		var currency string
		err := db.From(ctx).QueryRowContext(ctx,
			`DELETE FROM year_plans WHERE id = ? AND budget_id = ? RETURNING currency`, planID, budgetID).Scan(&currency)
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return currency, err
	})
}

func AddYearItem(ctx context.Context, budgetID, planID int64, edit YearItemEdit) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		edit, err := checkYearItem(ctx, budgetID, edit,
			`SELECT currency FROM year_plans WHERE id = ? AND budget_id = ?`, planID)
		if err != nil {
			return err
		}
		return insertYearItem(ctx, budgetID, planID, edit)
	})
}

func UpdateYearItem(ctx context.Context, budgetID, itemID int64, edit YearItemEdit) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		edit, err := checkYearItem(ctx, budgetID, edit,
			`SELECT p.currency FROM year_plan_items i JOIN year_plans p ON p.id = i.year_plan_id WHERE i.id = ? AND i.budget_id = ?`, itemID)
		if err != nil {
			return err
		}
		return changeOne(db.From(ctx).ExecContext(ctx,
			`UPDATE year_plan_items SET category_id = ?, name = ?, kind = ?, amount = ?, start_month = ?, end_month = ? WHERE id = ? AND budget_id = ?`,
			edit.CategoryID, edit.Name, edit.Kind, edit.Amount, edit.StartMonth, edit.EndMonth, itemID, budgetID))
	})
}

func DeleteYearItem(ctx context.Context, budgetID, itemID int64) error {
	return changeOne(db.From(ctx).ExecContext(ctx, `DELETE FROM year_plan_items WHERE id = ? AND budget_id = ?`, itemID, budgetID))
}

func checkYearItem(ctx context.Context, budgetID int64, edit YearItemEdit, selectCurrency string, id int64) (YearItemEdit, error) {
	var currency string
	err := db.From(ctx).QueryRowContext(ctx, selectCurrency, id, budgetID).Scan(&currency)
	if errors.Is(err, sql.ErrNoRows) {
		return edit, ErrNotFound
	}
	if err != nil {
		return edit, err
	}
	edit.Name = strings.TrimSpace(edit.Name)
	if edit.CategoryID != nil {
		edit.Name = ""
		category, err := GetCategory(ctx, budgetID, *edit.CategoryID)
		if err != nil {
			return edit, err
		}
		if category.Currency != currency {
			return edit, fmt.Errorf("choose a category in %s", currency)
		}
	} else if edit.Name == "" {
		return edit, fmt.Errorf("name is required")
	}
	if edit.Amount <= 0 {
		return edit, fmt.Errorf("amount must be more than zero")
	}
	if edit.Kind != YearItemMonthly && edit.Kind != YearItemTotal {
		return edit, fmt.Errorf("amount is either monthly or a total")
	}
	if edit.Kind == YearItemTotal && (edit.StartMonth == "" || edit.EndMonth == "") {
		return edit, fmt.Errorf("a total needs a first and a last month")
	}
	for _, month := range []string{edit.StartMonth, edit.EndMonth} {
		if month != "" && !validMonth(month) {
			return edit, fmt.Errorf("month must be YYYY-MM")
		}
	}
	if edit.EndMonth != "" && edit.EndMonth < edit.StartMonth {
		return edit, fmt.Errorf("the last month is before the first one")
	}
	return edit, nil
}

func insertYearItem(ctx context.Context, budgetID, planID int64, item YearItemEdit) error {
	_, err := db.From(ctx).ExecContext(ctx,
		`INSERT INTO year_plan_items (budget_id, year_plan_id, category_id, name, kind, amount, start_month, end_month) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		budgetID, planID, item.CategoryID, item.Name, item.Kind, item.Amount, item.StartMonth, item.EndMonth)
	return err
}

func changeOne(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
