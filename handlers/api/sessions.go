package api

import (
	"fmt"
	"net/http"

	lauth "go.laravel.com/auth"
	"go.laravel.com/web"
	"golang.org/x/crypto/bcrypt"

	"app/internal/auth"
	"app/models"
	"app/services"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func userJSON(u *auth.User) map[string]any {
	return map[string]any{"id": u.ID, "email": u.Email, "status": u.Status, "is_admin": u.IsAdmin}
}

func Register(r *web.Request) *web.Response {
	if services.From(r).RegistrationDisabled {
		return Fail(auth.ErrRegistrationDisabled)
	}
	body, bad := Bind[credentials](r)
	if bad != nil {
		return bad
	}
	u, err := auth.Register(r, body.Email, body.Password, services.From(r).AdminEmail)
	if err != nil {
		return Fail(err)
	}
	services.CaptureAs(r, u.ID, "user_registered", map[string]any{"status": u.Status, "source": "api"})
	return JSON(http.StatusCreated, userJSON(u))
}

func Login(r *web.Request) *web.Response {
	body, bad := Bind[credentials](r)
	if bad != nil {
		return bad
	}
	u, err := auth.Authenticate(r, body.Email, body.Password)
	if err != nil {
		return Fail(err)
	}
	user := models.User{ID: u.ID, Email: u.Email, Password: u.PasswordHash, Status: u.Status, IsAdmin: u.IsAdmin, CreatedAt: u.CreatedAt}
	if err := lauth.Login(r, &user, false); err != nil {
		return Fail(err)
	}
	services.IdentifyUser(r, u.ID, map[string]any{"email": u.Email, "is_admin": u.IsAdmin, "status": u.Status})
	services.CaptureAs(r, u.ID, "user_logged_in", map[string]any{"source": "api"})
	services.LogUserInfo(r, u.ID, "user logged in", "source", "api")
	return JSON(http.StatusOK, userJSON(u))
}

func Logout(r *web.Request) *web.Response {
	if lauth.Check(r) {
		if err := lauth.Logout(r); err != nil {
			return Fail(err)
		}
	}
	return JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func Me(r *web.Request) *web.Response {
	return JSON(http.StatusOK, models.CurrentUser(r))
}

func ChangePassword(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}](r)
	if bad != nil {
		return bad
	}
	if bcrypt.CompareHashAndPassword([]byte(models.CurrentUser(r).Password), []byte(body.CurrentPassword)) != nil {
		return Fail(fmt.Errorf("current password is wrong"))
	}
	if len(body.NewPassword) < 8 {
		return Fail(fmt.Errorf("password must be at least 8 characters"))
	}
	if len(body.NewPassword) > 72 {
		return Fail(fmt.Errorf("password must be at most 72 bytes"))
	}
	if err := lauth.UpdatePassword(r, body.NewPassword); err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, map[string]string{"ok": "true"})
}

func ListUsers(r *web.Request) *web.Response {
	users, err := auth.ListUsers(r)
	if err != nil {
		return Fail(err)
	}
	out := make([]map[string]any, 0, len(users))
	for i := range users {
		out = append(out, userJSON(&users[i]))
	}
	return JSON(http.StatusOK, out)
}

func ApproveUser(r *web.Request) *web.Response {
	return setStatus(r, "active")
}

func RejectUser(r *web.Request) *web.Response {
	return setStatus(r, "rejected")
}

func setStatus(r *web.Request, status string) *web.Response {
	if err := auth.SetStatus(r, pathID(r), status); err != nil {
		return Fail(err)
	}
	services.Capture(r, "user_status_changed", map[string]any{"new_status": status, "source": "api"})
	return JSON(http.StatusOK, map[string]string{"status": status})
}
