package labs

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/auth"
)

type Choice struct {
	YearPlan  *bool `json:"year_plan"`
	Rebalance *bool `json:"rebalance"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	if form.YearPlan != nil {
		if err := auth.SetLabsYearPlan(r, pages.UserID(r), *form.YearPlan); err != nil {
			return pages.Invalid("year_plan", err)
		}
	}
	if form.Rebalance != nil {
		if err := auth.SetLabsRebalance(r, pages.UserID(r), *form.Rebalance); err != nil {
			return pages.Invalid("rebalance", err)
		}
	}
	return web.Back()
}
