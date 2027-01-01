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

func userJSON(r *web.Request, id int64, email, status string) map[string]any {
	return map[string]any{"id": id, "email": email, "status": status, "is_admin": services.From(r).IsAdmin(email)}
}

func Register(r *web.Request) *web.Response {
	if services.From(r).RegistrationDisabled {
		return Fail(auth.ErrRegistrationDisabled)
	}
	body, bad := Bind[credentials](r)
	if bad != nil {
		return bad
	}
	u, err := auth.Register(r, body.Email, body.Password)
	if err != nil {
		return Fail(err)
	}
	services.CaptureAs(r, u.ID, "user_registered", map[string]any{"status": u.Status, "source": "api"})
	return JSON(http.StatusCreated, userJSON(r, u.ID, u.Email, u.Status))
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
	user := models.User{ID: u.ID, Email: u.Email, Password: u.PasswordHash, Status: u.Status, CreatedAt: u.CreatedAt}
	if err := lauth.Login(r, &user, false); err != nil {
		return Fail(err)
	}
	services.CaptureLogin(r, u, "api")
	return JSON(http.StatusOK, userJSON(r, u.ID, u.Email, u.Status))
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
	u := models.CurrentUser(r)
	return JSON(http.StatusOK, userJSON(r, u.ID, u.Email, u.Status))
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
	for _, u := range users {
		out = append(out, userJSON(r, u.ID, u.Email, u.Status))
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
	if pathID(r) == userID(r) {
		return Fail(auth.ErrOwnAccess)
	}
	if err := auth.SetStatus(r, pathID(r), status); err != nil {
		return Fail(err)
	}
	services.Capture(r, "user_status_changed", map[string]any{"changed_user_id": pathID(r), "new_status": status, "source": "api"})
	return JSON(http.StatusOK, map[string]string{"status": status})
}
