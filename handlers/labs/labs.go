package labs

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/auth"
)

type Choice struct {
	YearPlan bool `json:"year_plan"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SetLabsYearPlan(r, pages.UserID(r), form.YearPlan); err != nil {
		return pages.Invalid("year_plan", err)
	}
	return web.Back()
}
