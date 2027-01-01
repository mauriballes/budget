package commands_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/bootstrap"
	"app/internal/auth"
)

func TestSetUpAdminTakesTheAccountBackFromWhoeverRegisteredIt(t *testing.T) {
	options := bootstrap.Options()
	options.Env = config.NewEnv(map[string]string{
		"APP_KEY":     "base64:Cu95C7t/sCN3hAxsvkUbzRLHKdvZ0FSI/t8W8GpnMFo=",
		"DATA_DIR":    t.TempDir(),
		"LOG_LEVEL":   "error",
		"ADMIN_EMAIL": "Boss@Example.com",
	})
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	var out bytes.Buffer
	ctx := app.Context(context.Background())
	if err := app.Call(ctx, console.New(nil, &out, &out), "migrate", "--force"); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Register(ctx, "boss@example.com", "strangers-pass"); err != nil {
		t.Fatal(err)
	}

	setUp := func(password string) error {
		return app.Call(ctx, console.New(strings.NewReader(password+"\n"), &out, &out), "set-up-admin")
	}
	if err := setUp("short"); err == nil {
		t.Fatal("short password accepted")
	}
	if u, _ := auth.ByEmail(ctx, "boss@example.com"); u.Status != "pending" {
		t.Fatalf("status after a refused password = %s, want pending", u.Status)
	}
	if err := setUp("owners-pass"); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Authenticate(ctx, "boss@example.com", "owners-pass"); err != nil {
		t.Fatalf("owner's sign-in: %v", err)
	}
	if _, err := auth.Authenticate(ctx, "boss@example.com", "strangers-pass"); err != auth.ErrInvalidLogin {
		t.Fatalf("stranger's sign-in: %v", err)
	}
}
