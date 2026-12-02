package api

import (
	"net/http"

	"go.laravel.com/web"

	"app/internal/auth"
)

func CreateToken(r *web.Request) *web.Response {
	body, bad := Bind[struct {
		Name string `json:"name"`
	}](r)
	if bad != nil {
		return bad
	}
	if body.Name == "" {
		body.Name = "agent"
	}
	plain, prefix, err := auth.CreateToken(r, userID(r), body.Name)
	if err != nil {
		return Fail(err)
	}
	return JSON(http.StatusCreated, map[string]string{"token": plain, "prefix": prefix, "name": body.Name})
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
