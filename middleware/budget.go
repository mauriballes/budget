package middleware

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/pages"
	"app/internal/ledger"
	"app/models"
)

const viewOnly = "you can only view this budget"

type SessionBudget struct{}

func (SessionBudget) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}
	id, _ := r.Session().Value[int64](pages.SessionBudgetKey)
	budget, err := ledger.GetBudget(r, user.ID, id)
	if errors.Is(err, ledger.ErrNotFound) {
		budget, err = ledger.FirstBudget(r, user.ID)
	}
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(models.WithBudget(r, budget)))
}

type WriteToShownBudget struct{}

func (WriteToShownBudget) Handle(r *web.Request, next web.Next) *web.Response {
	shown := r.Header.Get("X-Budget")
	if r.Method == http.MethodGet || shown == "" || shown == strconv.FormatInt(models.CurrentBudget(r).ID, 10) {
		return next(r)
	}
	inertia.Flash(r, "error", "Nothing was saved: that page showed another budget. "+models.CurrentBudget(r).Name+" is open now.")
	return inertia.Location("/")
}

type EditBudget struct{}

func (EditBudget) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method != http.MethodGet && !models.CurrentBudget(r).CanEdit() {
		return web.Invalid("budget", viewOnly)
	}
	return next(r)
}

type APIEditBudget struct{}

func (APIEditBudget) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method != http.MethodGet && !models.CurrentBudget(r).CanEdit() {
		return api.Error(http.StatusForbidden, viewOnly)
	}
	return next(r)
}
