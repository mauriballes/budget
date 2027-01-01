package invitations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/internal/ledger"
	"app/services"
)

type NewInvitation struct {
	Email  string `json:"email"`
	Access string `json:"access"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[NewInvitation]()
	if err != nil {
		return web.Fail(err)
	}
	token, err := ledger.Invite(r, pages.UserID(r), pages.BudgetID(r), form.Email, form.Access, !services.From(r).RegistrationDisabled)
	if err != nil {
		return pages.Invalid("email", err)
	}
	services.Capture(r, "invitation_sent", map[string]any{"access": form.Access})
	inertia.Flash(r, "invitation", map[string]string{"email": form.Email, "link": r.Root() + "/join/" + token})
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.CancelInvitation(r, pages.UserID(r), pages.BudgetID(r), id); err != nil {
		return pages.Invalid("invitation", err)
	}
	pages.Toast(r, "Invitation cancelled")
	return web.Back()
}
