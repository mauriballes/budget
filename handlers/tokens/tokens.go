package tokens

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/auth"
	"app/services"
)

type NewToken struct {
	Name       string `json:"name"`
	Permission string `json:"permission"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[NewToken]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Name == "" {
		form.Name = "agent"
	}
	plain, _, err := auth.CreateToken(r, pages.UserID(r), pages.BudgetID(r), form.Name, form.Permission)
	if err != nil {
		return pages.Invalid("name", err)
	}
	services.Capture(r, "access_token_created", map[string]any{"permission": form.Permission, "source": "web"})
	inertia.Flash(r, "token", plain)
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	uid := pages.UserID(r)
	toks, err := auth.ListTokens(r, uid)
	if err != nil {
		return web.Fail(err)
	}
	name := ""
	for _, t := range toks {
		if t.ID == id {
			name = t.Name
		}
	}
	if err := auth.DeleteToken(r, uid, id); err != nil {
		return pages.Invalid("token", err)
	}
	pages.Toast(r, "Revoked %s", name)
	return web.Back()
}
