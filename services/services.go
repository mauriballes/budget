package services

import (
	"context"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/auth"
	"app/internal/db"
	"app/internal/httpapi"
	"app/internal/jev"
	"app/internal/ledger"
)

type Services struct {
	Legacy http.Handler
}

func New(env *config.Env, app *laravel.App) Services {
	conn, err := db.Open(env.String("DATA_DIR", "./data"))
	if err != nil {
		panic(err)
	}
	classifier := jev.New(env.String("TYPESAFE_API_KEY", ""))
	if u := env.String("JEV_BASE_URL", ""); u != "" {
		classifier.BaseURL = u
	}
	srv := &httpapi.Server{
		Auth:       &auth.Store{DB: conn, AdminEmail: env.String("ADMIN_EMAIL", "")},
		Ledger:     &ledger.Store{DB: conn},
		Classifier: classifier,
		Secret:     env.String("SESSION_SECRET", ""),
	}
	return Services{Legacy: srv.Handler()}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
