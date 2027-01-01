package middleware

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/models"
)

type YearPlanLab struct{}

func (YearPlanLab) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.CurrentUser(r).LabsYearPlan {
		return pages.NotFound("Year plan is off. Turn it on in Settings, under Labs.")
	}
	return next(r)
}
