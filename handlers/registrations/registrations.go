package registrations

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/handlers/sessions"
	"app/internal/auth"
	"app/services"
)

type Register struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Store(r *web.Request) *web.Response {
	if services.From(r).RegistrationDisabled {
		return pages.Invalid("email", auth.ErrRegistrationDisabled)
	}
	form, err := r.Bind[Register]()
	if err != nil {
		return web.Fail(err)
	}
	u, err := auth.Register(r, form.Email, form.Password, services.From(r).AdminEmail)
	switch {
	case errors.Is(err, auth.ErrEmailTaken):
		return web.Invalid("email", "email taken")
	case err != nil:
		return web.Invalid("email", err.Error())
	}
	services.CaptureAs(r, u.ID, "user_registered", map[string]any{"status": u.Status, "source": "web"})
	if u.Status == "pending" {
		inertia.Flash(r, "registered", true)
		return web.Back()
	}
	if err := sessions.LogIn(r, u); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}
