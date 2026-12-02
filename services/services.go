package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/jev"
	"app/internal/ynab"
)

type Services struct {
	AdminEmail string
	Classifier jev.Classifier
	YNAB       *ynab.Client
}

func New(env *config.Env, app *laravel.App) Services {
	classifier := jev.New(env.String("TYPESAFE_API_KEY", ""))
	if u := env.String("JEV_BASE_URL", ""); u != "" {
		classifier.BaseURL = u
	}
	return Services{
		AdminEmail: env.String("ADMIN_EMAIL", ""),
		Classifier: classifier,
		YNAB:       ynab.NewClient(env.String("YNAB_PAT", "")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
