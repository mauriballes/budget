package bootstrap

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"

	"app/commands"
	"app/database/migrations"
	"app/handlers/pages"
	"app/internal/ledger"
	appmiddleware "app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	var trustedProxies string
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Bare:   routes.Agents,
			Health: "/healthz",
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			configure(cfg, env)
			trustedProxies = env.String("TRUSTED_PROXIES", "")
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			configureMiddleware(m, cfg)
			if trustedProxies != "" {
				m.Proxies = strings.Split(trustedProxies, ",")
			}
		},
		Views:      resources.Views,
		Users:      []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Commands:   commands.All,
		Ticks: []laravel.Tick{
			{Name: "erase-expired-budgets", Every: time.Hour, Immediately: true, Run: ledger.EraseExpiredBudgets},
		},
		LogHandler: services.CaptureLoggedErrors,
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
	if cfg.App.Key == "" {
		if secret := env.String("SESSION_SECRET", ""); secret != "" {
			sum := sha256.Sum256([]byte("budget app key\x00" + secret))
			cfg.App.Key = "base64:" + base64.StdEncoding.EncodeToString(sum[:])
		}
	}
	if _, ok := env.Lookup("SERVER_PORT"); !ok {
		if port, err := strconv.Atoi(env.String("PORT", "")); err == nil {
			cfg.Server.Port = port
		}
	}
	if _, ok := env.Lookup("SESSION_DRIVER"); !ok {
		cfg.Session.Driver = "database"
	}
	if _, ok := env.Lookup("SESSION_TABLE"); !ok {
		cfg.Session.Table = "web_sessions"
	}
	if _, ok := env.Lookup("SESSION_LIFETIME"); !ok {
		cfg.Session.Lifetime = 30 * 24 * time.Hour
	}
	if _, ok := env.Lookup("BCRYPT_ROUNDS"); !ok {
		cfg.Hashing.Rounds = 10
	}
}

func configureMiddleware(m *laravel.Middleware, cfg *config.Config) {
	m.Proxies = []string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "::1/128", "fc00::/7"}
	m.Global.Remove(middleware.TrimStrings{}, middleware.ConvertEmptyStrings{})
	if cfg.App.URL == "http://localhost" {
		m.Global.Replace(middleware.TrustHosts{Hosts: []string{"*"}})
	}
	m.Web.Remove(middleware.ValidateCSRFToken{})
	m.Web.Append(appmiddleware.CSRFUnlessBearer{}, auth.Session[models.User]{}, appmiddleware.SessionBudget{})
	m.Web.Append(inertia.Middleware{
		Share:          pages.Share,
		ErrorPage:      "Error",
		EncryptHistory: true,
	})
}
