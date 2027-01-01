package yearplans

import (
	"context"
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/internal/money"
)

type NewPlan struct {
	Currency      string `json:"currency"`
	MonthlyIncome int64  `json:"monthly_income"`
	StartingMoney int64  `json:"starting_money"`
}

type Start struct {
	StartMonth    string `json:"start_month"`
	StartingMoney int64  `json:"starting_money"`
}

type Category struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Hidden bool   `json:"hidden"`
}

func Show(r *web.Request) *web.Response {
	budgetID := pages.BudgetID(r)
	currency, plan, err := shownPlan(r, budgetID, r.URL.Query().Get("currency"))
	if err != nil {
		return web.Fail(err)
	}
	all, err := ledger.ListCategories(r, budgetID)
	if err != nil {
		return web.Fail(err)
	}
	categories := []Category{}
	for _, c := range all {
		if c.Currency == string(currency) {
			categories = append(categories, Category{ID: c.ID, Name: c.Name, Hidden: c.Hidden})
		}
	}
	return inertia.Render("YearPlan", inertia.Props{"currency": currency, "plan": plan, "categories": categories})
}

func shownPlan(ctx context.Context, budgetID int64, asked string) (money.Currency, *ledger.YearPlan, error) {
	choices := []money.Currency{money.BOB, money.USD}
	if currency, err := money.ParseCurrency(asked); err == nil {
		choices = []money.Currency{currency}
	}
	for _, currency := range choices {
		plan, err := ledger.GetYearPlan(ctx, budgetID, string(currency))
		if !errors.Is(err, ledger.ErrNotFound) {
			return currency, plan, err
		}
	}
	return choices[0], nil, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[NewPlan]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.CreateYearPlan(r, pages.BudgetID(r), form.Currency, form.MonthlyIncome, form.StartingMoney); err != nil {
		return pages.Invalid("plan", err)
	}
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Start]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.UpdateYearPlanStart(r, pages.BudgetID(r), id, form.StartMonth, form.StartingMoney); err != nil {
		return pages.Invalid("plan", err)
	}
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	currency, err := ledger.DeleteYearPlan(r, pages.BudgetID(r), id)
	if err != nil {
		return pages.Invalid("plan", err)
	}
	return web.Redirect("/year-plan?currency=" + currency)
}
