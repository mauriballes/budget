package budgets

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type BudgetName struct {
	Name string `json:"name"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[BudgetName]()
	if err != nil {
		return web.Fail(err)
	}
	budget, err := ledger.CreateBudget(r, pages.UserID(r), form.Name)
	if err != nil {
		return pages.Invalid("name", err)
	}
	return pages.OpenBudget(r, budget)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[BudgetName]()
	if err != nil {
		return web.Fail(err)
	}
	budget, err := ledger.RenameBudget(r, pages.UserID(r), id, form.Name)
	if err != nil {
		return pages.Invalid("name", err)
	}
	pages.Toast(r, "Renamed to %s", budget.Name)
	return web.Back()
}
