package sessions

import (
	"errors"

	lauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/auth"
	"app/models"
	"app/services"
)

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Login", inertia.Props{"canRegister": !services.From(r).RegistrationDisabled})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	u, err := auth.Authenticate(r, form.Email, form.Password)
	switch {
	case errors.Is(err, auth.ErrInvalidLogin), errors.Is(err, auth.ErrPending), errors.Is(err, auth.ErrRejected):
		return web.Invalid("email", Refusal(err))
	case err != nil:
		return web.Fail(err)
	}
	if err := LogIn(r, u); err != nil {
		return web.Fail(err)
	}
	return lauth.RedirectIntended("/")
}

func Refusal(err error) string {
	switch {
	case errors.Is(err, auth.ErrInvalidLogin):
		return "Wrong email or password."
	case errors.Is(err, auth.ErrPending):
		return "An admin has not approved your account yet."
	case errors.Is(err, auth.ErrRejected):
		return "An admin rejected your account."
	}
	return err.Error()
}

func Destroy(r *web.Request) *web.Response {
	if lauth.Check(r) {
		if err := lauth.Logout(r); err != nil {
			return web.Fail(err)
		}
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}

func LogIn(r *web.Request, u *auth.User) error {
	user := models.User{ID: u.ID, Email: u.Email, Password: u.PasswordHash, Status: u.Status, IsAdmin: u.IsAdmin, CreatedAt: u.CreatedAt}
	if err := lauth.Login(r, &user, false); err != nil {
		return err
	}
	services.IdentifyUser(r, u.ID, map[string]any{"email": u.Email, "is_admin": u.IsAdmin, "status": u.Status})
	services.CaptureAs(r, u.ID, "user_logged_in", map[string]any{"source": "web"})
	services.LogUserInfo(r, u.ID, "user logged in", "source", "web")
	return nil
}
