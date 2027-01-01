package services

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/posthog/posthog-go/v2"
	lauth "go.laravel.com/auth"
	"go.laravel.com/config"

	"app/internal/auth"
)

var (
	posthogMu     sync.Mutex
	posthogClient posthog.Client
)

func openPostHog(env *config.Env) posthog.Client {
	token := strings.TrimSpace(env.String("POSTHOG_PROJECT_TOKEN", ""))
	if token == "" {
		return nil
	}
	posthogMu.Lock()
	defer posthogMu.Unlock()
	if posthogClient != nil {
		return posthogClient
	}
	client, err := posthog.NewWithConfig(token, posthog.Config{
		Endpoint:        env.String("POSTHOG_HOST", "https://us.i.posthog.com"),
		ShutdownTimeout: 5 * time.Second,
	})
	if err != nil {
		slog.Warn("PostHog client could not be created, events will be missed", "error", err)
		return nil
	}
	posthogClient = client
	return client
}

func ClosePostHog() {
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

func CaptureLoggedErrors(next slog.Handler, env *config.Env) (slog.Handler, error) {
	client := openPostHog(env)
	if client == nil {
		return next, nil
	}
	return posthog.NewSlogCaptureHandler(next, client,
		posthog.WithMinCaptureLevel(slog.LevelError),
		posthog.WithDistinctIDFn(func(ctx context.Context, _ slog.Record) string {
			if id := lauth.ID(ctx); id != "" {
				return id
			}
			return "server"
		}),
	), nil
}

func CaptureLogin(ctx context.Context, user *auth.User, source string) {
	services := From(ctx)
	if services.PostHog == nil {
		return
	}
	id := strconv.FormatInt(user.ID, 10)
	person := posthog.NewProperties().Set("is_admin", services.IsAdmin(user.Email)).Set("status", user.Status)
	if err := services.PostHog.Enqueue(posthog.Identify{DistinctId: id, Properties: person}); err != nil {
		slog.WarnContext(ctx, "PostHog identify could not be enqueued", "error", err)
	}
	CaptureAs(ctx, user.ID, "user_logged_in", map[string]any{"source": source})
}

func CaptureAs(ctx context.Context, userID int64, event string, props map[string]any) {
	capture(ctx, strconv.FormatInt(userID, 10), event, props)
}

func Capture(ctx context.Context, event string, props map[string]any) {
	if id := lauth.ID(ctx); id != "" {
		capture(ctx, id, event, props)
	}
}

func capture(ctx context.Context, distinctID, event string, props map[string]any) {
	client := From(ctx).PostHog
	if client == nil {
		return
	}
	if err := client.Enqueue(posthog.Capture{DistinctId: distinctID, Event: event, Properties: props}); err != nil {
		slog.WarnContext(ctx, "PostHog event could not be enqueued", "event", event, "error", err)
	}
}
