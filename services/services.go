package services

import (
	"context"
	"strings"

	"github.com/posthog/posthog-go/v2"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/jev"
	"app/internal/ynab"
)

type Services struct {
	AdminEmail           string
	RegistrationDisabled bool
	Classifier           jev.Classifier
	YNAB                 *ynab.Client
	PostHog              posthog.Client
}

func New(env *config.Env, app *laravel.App) Services {
	var classifier jev.Classifier
	key, baseURL := env.String("TYPESAFE_API_KEY", ""), env.String("JEV_BASE_URL", "")
	if key != "" || baseURL != "" {
		c := jev.New(key)
		if baseURL != "" {
			c.BaseURL = baseURL
		}
		classifier = c
	}
	return Services{
		AdminEmail:           env.String("ADMIN_EMAIL", ""),
		RegistrationDisabled: env.Bool("REGISTRATION_DISABLED", false),
		Classifier:           classifier,
		YNAB:                 ynab.NewClient(env.String("YNAB_PAT", "")),
		PostHog:              openPostHog(env),
	}
}

func (s *Services) IsAdmin(email string) bool {
	admin := strings.ToLower(strings.TrimSpace(s.AdminEmail))
	return admin != "" && strings.ToLower(email) == admin
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
