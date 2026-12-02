package passwords

import (
	lauth "go.laravel.com/auth"
	"go.laravel.com/web"
	"golang.org/x/crypto/bcrypt"

	"app/handlers/pages"
	"app/models"
)

type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(models.CurrentUser(r).Password), []byte(form.CurrentPassword)) != nil {
		return web.Invalid("current_password", "current password is wrong")
	}
	if len(form.NewPassword) < 8 {
		return web.Invalid("new_password", "password must be at least 8 characters")
	}
	if len(form.NewPassword) > 72 {
		return web.Invalid("new_password", "password must be at most 72 bytes")
	}
	if err := lauth.UpdatePassword(r, form.NewPassword); err != nil {
		return web.Fail(err)
	}
	pages.Toast(r, "Password changed")
	return web.Back()
}
