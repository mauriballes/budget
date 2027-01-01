package services

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	otellog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
)

var (
	posthogLogProvider *otellog.LoggerProvider
	posthogLogger      *slog.Logger
)

func startPostHogLogs(env *config.Env, token, host string) {
	if posthogLogger != nil {
		return
	}
	ctx := context.Background()
	exporter, err := otlploghttp.New(ctx,
		otlploghttp.WithEndpointURL(strings.TrimRight(host, "/")+"/i/v1/logs"),
		otlploghttp.WithHeaders(map[string]string{"Authorization": "Bearer " + token}),
	)
	if err != nil {
		slog.Warn("PostHog log exporter could not be created, logs will be missed", "error", err)
		return
	}
	res, err := resource.Merge(
		resource.Default(),
		resource.NewSchemaless(attribute.String("service.name", env.String("OTEL_SERVICE_NAME", "budget"))),
	)
	if err != nil {
		res = resource.Default()
	}
	posthogLogProvider = otellog.NewLoggerProvider(
		otellog.WithResource(res),
		otellog.WithProcessor(otellog.NewBatchProcessor(exporter)),
	)
	posthogLogger = otelslog.NewLogger("app/posthog", otelslog.WithLoggerProvider(posthogLogProvider))
}

func LogInfo(ctx context.Context, msg string, args ...any) {
	if posthogLogger == nil {
		return
	}
	posthogLogger.InfoContext(ctx, msg, args...)
}

func LogUserInfo(ctx context.Context, userID int64, msg string, args ...any) {
	LogInfo(ctx, msg, append([]any{"posthogDistinctId", DistinctID(userID)}, args...)...)
}

func closePostHogLogs() {
	if posthogLogProvider == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := posthogLogProvider.Shutdown(ctx); err != nil {
		slog.Warn("error closing PostHog log exporter", "error", err)
	}
	posthogLogProvider = nil
	posthogLogger = nil
}
