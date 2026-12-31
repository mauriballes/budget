package join

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/handlers/sessions"
	"app/internal/auth"
	"app/internal/ledger"
	"app/models"
)

type Credentials struct {
	Password string `json:"password"`
}

func Show(r *web.Request) *web.Response {
	invitation, err := ledger.FindInvitation(r, r.PathValue("token"))
	if errors.Is(err, ledger.ErrInvitationInvalid) {
		return inertia.Render("Join", inertia.Props{"invitation": nil})
	}
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Join", inertia.Props{"invitation": invitation})
}

func Store(r *web.Request) *web.Response {
	token := r.PathValue("token")
	if user := models.CurrentUser(r); user != nil {
		budget, err := ledger.AcceptInvitation(r, user.ID, token)
		if err != nil {
			return pages.Invalid("invitation", err)
		}
		return pages.OpenBudget(r, budget)
	}
	form, err := r.Bind[Credentials]()
	if err != nil {
		return web.Fail(err)
	}
	invitation, err := ledger.FindInvitation(r, token)
	if err != nil {
		return web.Invalid("password", err.Error())
	}
	user, err := auth.Authenticate(r, invitation.Email, form.Password)
	if err != nil {
		return web.Invalid("password", sessions.Refusal(err))
	}
	budget, err := ledger.AcceptInvitation(r, user.ID, token)
	if err != nil {
		return web.Invalid("password", err.Error())
	}
	if err := sessions.LogIn(r, user); err != nil {
		return web.Fail(err)
	}
	return pages.OpenBudget(r, budget)
}
