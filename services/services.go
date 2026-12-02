package services

import (
	"context"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/httpapi"
	"app/internal/jev"
	"app/internal/ynab"
)

type Services struct {
	Legacy http.Handler
	YNAB   *ynab.Client
}

func New(env *config.Env, app *laravel.App) Services {
	classifier := jev.New(env.String("TYPESAFE_API_KEY", ""))
	if u := env.String("JEV_BASE_URL", ""); u != "" {
		classifier.BaseURL = u
	}
	srv := &httpapi.Server{
		AdminEmail: env.String("ADMIN_EMAIL", ""),
		Classifier: classifier,
		Secret:     env.String("SESSION_SECRET", ""),
	}
	return Services{Legacy: srv.Handler(), YNAB: ynab.NewClient(env.String("YNAB_PAT", ""))}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
