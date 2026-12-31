package join

import (
	"context"
	"errors"

	"go.laravel.com/db"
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
		return inertia.Render("Join", inertia.Props{"invitation": nil, "hasAccount": false})
	}
	if err != nil {
		return web.Fail(err)
	}
	_, err = auth.ByEmail(r, invitation.Email)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		return web.Fail(err)
	}
	return inertia.Render("Join", inertia.Props{"invitation": invitation, "hasAccount": err == nil})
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
	var user *auth.User
	budget, err := db.TransactionValue(r, func(ctx context.Context) (*ledger.Budget, error) {
		invitation, err := ledger.FindInvitation(ctx, token)
		if err != nil {
			return nil, err
		}
		if _, err = auth.ByEmail(ctx, invitation.Email); errors.Is(err, auth.ErrNotFound) {
			user, err = auth.RegisterInvited(ctx, invitation.Email, form.Password)
		} else if err == nil {
			user, err = auth.Authenticate(ctx, invitation.Email, form.Password)
		}
		if err != nil {
			return nil, err
		}
		return ledger.AcceptInvitation(ctx, user.ID, token)
	})
	if err != nil {
		return web.Invalid("password", sessions.Refusal(err))
	}
	if err := sessions.LogIn(r, user); err != nil {
		return web.Fail(err)
	}
	return pages.OpenBudget(r, budget)
}
