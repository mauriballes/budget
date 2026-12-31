package members

import (
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/models"
)

type MemberAccess struct {
	Access string `json:"access"`
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[MemberAccess]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.SetMemberAccess(r, pages.UserID(r), pages.BudgetID(r), id, form.Access); err != nil {
		return pages.Invalid("access", err)
	}
	pages.Toast(r, "Access changed")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.RemoveMember(r, pages.UserID(r), pages.BudgetID(r), id); err != nil {
		return pages.Invalid("member", err)
	}
	if id == pages.UserID(r) {
		pages.Toast(r, "You left %s", models.CurrentBudget(r).Name)
		return web.Redirect("/")
	}
	pages.Toast(r, "Access removed")
	return web.Back()
}
