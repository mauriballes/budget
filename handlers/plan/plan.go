package plan

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
)

func Show(r *web.Request) *web.Response {
	groups, err := pages.Groups(r, pages.UserID(r), pages.Month(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Plan", inertia.Props{"groups": groups})
}
