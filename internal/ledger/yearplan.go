package ledger

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/db"
)

const (
	YearItemMonthly = "monthly"
	YearItemTotal   = "total"

	yearPlanMonths = 12
)

type YearPlan struct {
	ID            int64       `json:"id"`
	Currency      string      `json:"currency"`
	StartMonth    string      `json:"start_month"`
	StartingMoney int64       `json:"starting_money"`
	MonthlyIncome int64       `json:"monthly_income"`
	Months        []YearMonth `json:"months"`
	Items         []YearItem  `json:"items"`
	Outside       []YearItem  `json:"outside"`
}

type YearMonth struct {
	Month        string `json:"month"`
	Income       int64  `json:"income"`
	OwnIncome    *int64 `json:"own_income"`
	Planned      int64  `json:"planned"`
	Left         int64  `json:"left"`
	RunningTotal int64  `json:"running_total"`
}

type YearItem struct {
	ID         int64    `json:"id"`
	CategoryID *int64   `json:"category_id"`
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Amount     int64    `json:"amount"`
	StartMonth string   `json:"start_month"`
	EndMonth   string   `json:"end_month"`
	Months     []*int64 `json:"months"`
}

func (i YearItem) inMonth(month string) *int64 {
	if month < i.StartMonth || (i.EndMonth != "" && month > i.EndMonth) {
		return nil
	}
	if i.Kind == YearItemMonthly {
		return &i.Amount
	}
	months := monthsThrough(i.StartMonth, i.EndMonth)
	share := i.Amount / months
	if monthsThrough(i.StartMonth, month) <= i.Amount%months {
		share++
	}
	return &share
}

func GetYearPlan(ctx context.Context, budgetID int64, currency string) (*YearPlan, error) {
	plan := YearPlan{Currency: currency, Months: []YearMonth{}, Items: []YearItem{}, Outside: []YearItem{}}
	err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id, start_month, starting_money, monthly_income FROM year_plans WHERE budget_id = ? AND currency = ?`, budgetID, currency,
	).Scan(&plan.ID, &plan.StartMonth, &plan.StartingMoney, &plan.MonthlyIncome)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	incomes, err := yearIncomes(ctx, budgetID, plan.ID)
	if err != nil {
		return nil, err
	}
	items, err := yearItems(ctx, budgetID, plan.ID)
	if err != nil {
		return nil, err
	}
	for n := range yearPlanMonths {
		month := YearMonth{Month: addMonths(plan.StartMonth, n), Income: plan.MonthlyIncome}
		if own, ok := incomes[month.Month]; ok {
			month.Income, month.OwnIncome = own, &own
		}
		plan.Months = append(plan.Months, month)
	}
	for _, item := range items {
		counted := false
		for n := range plan.Months {
			amount := item.inMonth(plan.Months[n].Month)
			item.Months = append(item.Months, amount)
			if amount != nil {
				plan.Months[n].Planned += *amount
				counted = true
			}
		}
		if counted {
			plan.Items = append(plan.Items, item)
		} else {
			plan.Outside = append(plan.Outside, item)
		}
	}
	running := plan.StartingMoney
	for n := range plan.Months {
		month := &plan.Months[n]
		month.Left = month.Income - month.Planned
		running += month.Left
		month.RunningTotal = running
	}
	return &plan, nil
}

func yearIncomes(ctx context.Context, budgetID, planID int64) (map[string]int64, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT month, amount FROM year_plan_incomes WHERE budget_id = ? AND year_plan_id = ?`, budgetID, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var month string
		var amount int64
		if err := rows.Scan(&month, &amount); err != nil {
			return nil, err
		}
		out[month] = amount
	}
	return out, rows.Err()
}

func yearItems(ctx context.Context, budgetID, planID int64) ([]YearItem, error) {
	rows, err := db.From(ctx).QueryContext(ctx,
		`SELECT i.id, i.category_id, COALESCE(c.name, i.name), i.kind, i.amount, i.start_month, i.end_month
		 FROM year_plan_items i LEFT JOIN categories c ON c.id = i.category_id
		 WHERE i.budget_id = ? AND i.year_plan_id = ? ORDER BY i.start_month, i.id`, budgetID, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []YearItem
	for rows.Next() {
		var i YearItem
		if err := rows.Scan(&i.ID, &i.CategoryID, &i.Name, &i.Kind, &i.Amount, &i.StartMonth, &i.EndMonth); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func addMonths(month string, n int) string {
	t, _ := time.Parse("2006-01", month)
	return t.AddDate(0, n, 0).Format("2006-01")
}
