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
	"app/services"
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
	hasAccount, err := accountExists(r, invitation.Email)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Join", inertia.Props{
		"invitation":  invitation,
		"hasAccount":  hasAccount,
		"canRegister": !services.From(r).RegistrationDisabled,
	})
}

func Store(r *web.Request) *web.Response {
	token := r.PathValue("token")
	if user := models.CurrentUser(r); user != nil {
		budget, err := ledger.AcceptInvitation(r, user.ID, token)
		if err != nil {
			return pages.Invalid("invitation", err)
		}
		services.CaptureAs(r, user.ID, "invitation_accepted", map[string]any{"budget_id": budget.ID})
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
	hasAccount, err := accountExists(r, invitation.Email)
	if err != nil {
		return web.Fail(err)
	}
	if !hasAccount {
		return register(r, token, invitation.Email, form.Password)
	}
	user, err := auth.Authenticate(r, invitation.Email, form.Password)
	if err != nil {
		return web.Invalid("password", sessions.Refusal(err))
	}
	budget, err := ledger.AcceptInvitation(r, user.ID, token)
	if err != nil {
		return web.Invalid("password", err.Error())
	}
	services.CaptureAs(r, user.ID, "invitation_accepted", map[string]any{"budget_id": budget.ID})
	if err := sessions.LogIn(r, user); err != nil {
		return web.Fail(err)
	}
	return pages.OpenBudget(r, budget)
}

func register(r *web.Request, token, email, password string) *web.Response {
	if services.From(r).RegistrationDisabled {
		return web.Invalid("password", "signups are closed")
	}
	var user *auth.User
	var budget *ledger.Budget
	err := db.Transaction(r, func(ctx context.Context) error {
		var err error
		if user, err = auth.Register(ctx, email, password); err != nil {
			return err
		}
		budget, err = ledger.AcceptInvitation(ctx, user.ID, token)
		return err
	})
	if err != nil {
		return web.Invalid("password", err.Error())
	}
	services.CaptureAs(r, user.ID, "user_registered", map[string]any{"status": user.Status, "source": "invitation"})
	services.CaptureAs(r, user.ID, "invitation_accepted", map[string]any{"budget_id": budget.ID})
	inertia.Flash(r, "registered", true)
	return web.Redirect("/join/" + token)
}

func accountExists(ctx context.Context, email string) (bool, error) {
	_, err := auth.ByEmail(ctx, email)
	if errors.Is(err, auth.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
