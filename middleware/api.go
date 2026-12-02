package middleware

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/handlers/api"
	authstore "app/internal/auth"
	"app/models"
)

type APIUser struct{}

func (APIUser) Handle(r *web.Request, next web.Next) *web.Response {
	if r.BearerToken() != "" {
		return AgentToken{}.Handle(r, next)
	}
	if models.CurrentUser(r) == nil {
		return api.Error(http.StatusUnauthorized, "unauthorized")
	}
	return next(r)
}

type AgentToken struct{}

func (AgentToken) Handle(r *web.Request, next web.Next) *web.Response {
	token := r.BearerToken()
	if token == "" {
		return api.Error(http.StatusUnauthorized, "unauthorized")
	}
	user, err := tokenOwner(r, token)
	if err != nil {
		return api.Fail(err)
	}
	return auth.Via(func(*web.Request) (*models.User, error) { return user, nil }).Handle(r, next)
}

func tokenOwner(r *web.Request, token string) (*models.User, error) {
	owner, err := authstore.UserForToken(r, token)
	if err != nil {
		return nil, err
	}
	return &models.User{ID: owner.ID, Email: owner.Email, Password: owner.PasswordHash, Status: owner.Status, IsAdmin: owner.IsAdmin, CreatedAt: owner.CreatedAt}, nil
}

type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.CurrentUser(r).IsAdmin {
		return api.Error(http.StatusForbidden, "forbidden")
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
