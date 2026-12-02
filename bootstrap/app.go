package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Bare:   routes.Legacy,
			Health: "/healthz",
		},
		Drivers:  []db.Driver{sqlite.Driver},
		Services: laravel.BuildServices(services.New),
	}
}
