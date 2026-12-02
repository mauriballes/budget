package categorygroups

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
)

type GroupName struct {
	Name string `json:"name"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[GroupName]()
	if err != nil {
		return web.Fail(err)
	}
	g, err := ledger.CreateGroup(r, pages.UserID(r), form.Name)
	if err != nil {
		return pages.Invalid("name", err)
	}
	inertia.Flash(r, "group_id", g.ID)
	pages.Toast(r, "Added group %s", form.Name)
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[GroupName]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := ledger.RenameGroup(r, pages.UserID(r), id, form.Name); err != nil {
		return pages.Invalid("name", err)
	}
	pages.Toast(r, "Group saved")
	return web.Back()
}
