package users

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/auth"
	"app/models"
	"app/services"
)

type User struct {
	ID      int64  `json:"id"`
	Email   string `json:"email"`
	Status  string `json:"status"`
	IsAdmin bool   `json:"is_admin"`
}

type AdminOnly struct{}

func (AdminOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.CurrentUser(r).IsAdmin {
		return web.Abortf(http.StatusForbidden, "Only admins can see this page.")
	}
	return next(r)
}

func Index(r *web.Request) *web.Response {
	all, err := auth.ListUsers(r)
	if err != nil {
		return web.Fail(err)
	}
	out := make([]User, 0, len(all))
	for _, u := range all {
		out = append(out, User{ID: u.ID, Email: u.Email, Status: u.Status, IsAdmin: u.IsAdmin})
	}
	return inertia.Render("Admin", inertia.Props{"users": out})
}

func SetStatus(r *web.Request, status, verb string) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	u, err := auth.ByID(r, id)
	if err != nil {
		return pages.Invalid("user", err)
	}
	if err := auth.SetStatus(r, id, status); err != nil {
		return pages.Invalid("user", err)
	}
	services.Capture(r, "user_status_changed", map[string]any{"new_status": status, "source": "web"})
	pages.Toast(r, "%s %s", verb, u.Email)
	return web.Back()
}
