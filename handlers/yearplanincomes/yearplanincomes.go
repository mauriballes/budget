package yearplanincomes

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type Income struct {
	MonthlyIncome int64             `json:"monthly_income"`
	Months        map[string]*int64 `json:"months"`
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Income]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.UpdateYearPlanIncome(r, pages.BudgetID(r), id, form.MonthlyIncome, form.Months); err != nil {
		return pages.Invalid("income", err)
	}
	return web.Back()
}
