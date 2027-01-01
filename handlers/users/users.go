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
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Status    string `json:"status"`
	IsAdmin   bool   `json:"is_admin"`
	CreatedAt string `json:"created_at"`
}

type AdminOnly struct{}

func (AdminOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).IsAdmin(models.CurrentUser(r).Email) {
		return web.Abort(http.StatusNotFound)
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
		out = append(out, User{ID: u.ID, Email: u.Email, Status: u.Status, IsAdmin: services.From(r).IsAdmin(u.Email), CreatedAt: u.CreatedAt})
	}
	return inertia.Render("Admin/Users", inertia.Props{"users": out})
}

func SetStatus(r *web.Request, status, verb string) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if id == pages.UserID(r) {
		return pages.Invalid("user", auth.ErrOwnAccess)
	}
	u, err := auth.ByID(r, id)
	if err != nil {
		return pages.Invalid("user", err)
	}
	if err := auth.SetStatus(r, id, status); err != nil {
		return pages.Invalid("user", err)
	}
	services.Capture(r, "user_status_changed", map[string]any{"changed_user_id": id, "new_status": status, "source": "web"})
	pages.Toast(r, "%s %s", verb, u.Email)
	return web.Back()
}
