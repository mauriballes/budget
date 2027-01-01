package api

import (
	"net/http"

	"go.laravel.com/web"

	"app/internal/auth"
	"app/services"
)

func CreateToken(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Name       string `json:"name"`
		Permission string `json:"permission"`
	}](r)
	if bad != nil {
		return bad
	}
	if body.Name == "" {
		body.Name = "agent"
	}
	if body.Permission == "" {
		body.Permission = auth.PermissionNotes
	}
	plain, prefix, err := auth.CreateToken(r, userID(r), budgetID(r), body.Name, body.Permission)
	if err != nil {
		return Fail(err)
	}
	services.Capture(r, "access_token_created", map[string]any{"permission": body.Permission, "source": "api"})
	return JSON(http.StatusCreated, map[string]string{"token": plain, "prefix": prefix, "name": body.Name, "permission": body.Permission})
}

func ListTokens(r *web.Request) *web.Response {
	toks, err := auth.ListTokens(r, userID(r))
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusOK, toks)
}

func DeleteToken(r *web.Request) *web.Response {
	if err := auth.DeleteToken(r, userID(r), pathID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}
