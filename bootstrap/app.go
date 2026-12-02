package bootstrap

import (
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"app/commands"
	"app/database/migrations"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Bare:   routes.Legacy,
			Health: "/healthz",
		},
		Configure:  configure,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Commands:   commands.All,
		Services:   laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	if cfg.Database.URL == "" {
		dir, _ := filepath.Abs(env.String("DATA_DIR", "./data"))
		_ = os.MkdirAll(dir, 0o755)
		cfg.Database.URL = "sqlite://" + filepath.Join(dir, "budget.db")
	}
	cfg.Database.MaxConnections = 1
}
