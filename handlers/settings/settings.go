package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/auth"
)

func Show(r *web.Request) *web.Response {
	uid := pages.UserID(r)
	groups, err := pages.Groups(r, uid, pages.Month(r))
	if err != nil {
		return web.Fail(err)
	}
	tokens, err := pages.OrEmpty(auth.ListTokens(r, uid))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings", inertia.Props{"groups": groups, "tokens": tokens})
}
