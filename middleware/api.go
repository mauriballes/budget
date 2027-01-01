package middleware

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/handlers/api"
	authstore "app/internal/auth"
	"app/internal/ledger"
	"app/models"
	"app/services"
)

type APIUser struct{ TokenPermission string }

func (m APIUser) Handle(r *web.Request, next web.Next) *web.Response {
	if r.BearerToken() != "" {
		return AgentToken{Permission: m.TokenPermission}.Handle(r, next)
	}
	if models.CurrentUser(r) == nil {
		return api.Error(http.StatusUnauthorized, "unauthorized")
	}
	return next(r)
}

type AgentToken struct{ Permission string }

func (m AgentToken) Handle(r *web.Request, next web.Next) *web.Response {
	token := r.BearerToken()
	if token == "" {
		return api.Error(http.StatusUnauthorized, "unauthorized")
	}
	user, granted, err := tokenOwner(r, token)
	if err != nil {
		return api.Fail(err)
	}
	if m.Permission != "" && granted.Permission != m.Permission {
		return api.Error(http.StatusForbidden, "this needs a token with the "+m.Permission+" permission")
	}
	budget, err := ledger.GetBudget(r, user.ID, granted.BudgetID)
	if err != nil {
		return api.Fail(err)
	}
	r = r.WithContext(models.WithBudget(r, budget))
	return auth.Via(func(*web.Request) (*models.User, error) { return user, nil }).Handle(r, next)
}

func tokenOwner(r *web.Request, token string) (*models.User, *authstore.Token, error) {
	owner, granted, err := authstore.UserForToken(r, token)
	if err != nil {
		return nil, nil, err
	}
	return &models.User{ID: owner.ID, Email: owner.Email, Password: owner.PasswordHash, Status: owner.Status, CreatedAt: owner.CreatedAt}, granted, nil
}

type SessionOnly struct{}

func (SessionOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if r.BearerToken() != "" {
		return api.Error(http.StatusForbidden, "agent tokens can't do this; sign in instead")
	}
	return next(r)
}

type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).IsAdmin(models.CurrentUser(r).Email) {
		return api.Error(http.StatusNotFound, "not found")
	}
	return next(r)
}

type CSRFUnlessBearer struct{}

func (CSRFUnlessBearer) Handle(r *web.Request, next web.Next) *web.Response {
	if r.BearerToken() != "" {
		return next(r)
	}
	return middleware.ValidateCSRFToken{}.Handle(r, next)
}
