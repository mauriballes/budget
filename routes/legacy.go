package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/services"
)

func Legacy(route *routing.Router, cfg *config.Config) {
	route.Handle("/{path...}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		services.From(r.Context()).Legacy.ServeHTTP(w, r)
	}))
}
