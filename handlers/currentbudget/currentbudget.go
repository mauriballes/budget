package currentbudget

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type Choice struct {
	BudgetID int64 `json:"budget_id"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	budget, err := ledger.GetBudget(r, pages.UserID(r), form.BudgetID)
	if err != nil {
		return pages.Invalid("budget_id", err)
	}
	return pages.OpenBudget(r, budget)
}
