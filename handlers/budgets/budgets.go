package budgets

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/services"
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
	services.Capture(r, "budget_created", map[string]any{"budget_id": budget.ID})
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

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[BudgetName]()
	if err != nil {
		return web.Fail(err)
	}
	budget, err := ledger.DeleteBudget(r, pages.UserID(r), id, form.Name)
	if err != nil {
		return pages.Invalid("name", err)
	}
	pages.Toast(r, "Deleted %s. You can restore it from Settings for %d days.", budget.Name, ledger.TrashDays)
	return web.Redirect("/")
}

func Restore(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	budget, err := ledger.RestoreBudget(r, pages.UserID(r), id)
	if err != nil {
		return pages.Invalid("budget", err)
	}
	pages.Toast(r, "Restored %s", budget.Name)
	return pages.OpenBudget(r, budget)
}
