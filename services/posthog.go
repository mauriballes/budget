package services

import (
	"context"
	"log"
	"log/slog"
	"strconv"
	"strings"
	"sync"

	"github.com/posthog/posthog-go/v2"
	"go.laravel.com/config"

	"app/models"
)

var (
	posthogMu     sync.Mutex
	posthogClient posthog.Client
)

func newPostHog(env *config.Env) posthog.Client {
	token := strings.TrimSpace(env.String("POSTHOG_PROJECT_TOKEN", ""))
	if token == "" {
		if env.String("APP_ENV", "") != "production" {
			slog.Warn("POSTHOG_PROJECT_TOKEN variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once POSTHOG_PROJECT_TOKEN is configured")
		}
		return nil
	}
	host := strings.TrimSpace(env.String("POSTHOG_HOST", ""))
	if host == "" {
		host = "https://us.i.posthog.com"
	}

	posthogMu.Lock()
	defer posthogMu.Unlock()
	if posthogClient != nil {
		return posthogClient
	}
	client, err := posthog.NewWithConfig(token, posthog.Config{Endpoint: host})
	if err != nil {
		slog.Warn("PostHog client could not be created, events will be missed", "error", err)
		return nil
	}
	posthogClient = client
	captureLoggedErrors(client)
	startPostHogLogs(env, token, host)
	LogInfo(context.Background(), "app started with PostHog logging enabled", "app_env", env.String("APP_ENV", ""))
	return client
}

func captureLoggedErrors(client posthog.Client) {
	logWriter, logFlags := log.Writer(), log.Flags()
	handler := posthog.NewSlogCaptureHandler(slog.Default().Handler(), client,
		posthog.WithDistinctIDFn(func(ctx context.Context, _ slog.Record) string {
			if ctx != nil {
				if user := models.CurrentUser(ctx); user != nil {
					return strconv.FormatInt(user.ID, 10)
				}
			}
			return "server"
		}),
	)
	slog.SetDefault(slog.New(handler))
	log.SetOutput(logWriter)
	log.SetFlags(logFlags)
}

func DistinctID(userID int64) string {
	return strconv.FormatInt(userID, 10)
}

func IdentifyUser(ctx context.Context, userID int64, person map[string]any) {
	client := From(ctx).PostHog
	if client == nil {
		return
	}
	props := posthog.NewProperties()
	for key, value := range person {
		props.Set(key, value)
	}
	if err := client.Enqueue(posthog.Identify{DistinctId: DistinctID(userID), Properties: props}); err != nil {
		slog.Warn("PostHog identify could not be enqueued", "error", err)
	}
}

func CaptureAs(ctx context.Context, userID int64, event string, props map[string]any) {
	client := From(ctx).PostHog
	if client == nil {
		return
	}
	properties := posthog.NewProperties()
	for key, value := range props {
		properties.Set(key, value)
	}
	if err := client.Enqueue(posthog.Capture{DistinctId: DistinctID(userID), Event: event, Properties: properties}); err != nil {
		slog.Warn("PostHog event could not be enqueued", "event", event, "error", err)
	}
}

func Capture(ctx context.Context, event string, props map[string]any) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return
	}
	CaptureAs(ctx, user.ID, event, props)
}

func ClosePostHog() {
	closePostHogLogs()
	posthogMu.Lock()
	defer posthogMu.Unlock()
	if posthogClient == nil {
		return
	}
	if err := posthogClient.Close(); err != nil {
		slog.Warn("error closing PostHog client", "error", err)
	}
	posthogClient = nil
}
