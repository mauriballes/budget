package commands_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"app/commands"
	"app/internal/auth"
	"app/tests"
)

func TestResetPassword(t *testing.T) {
	ctx := tests.New(t).Context()
	u, err := auth.Register(ctx, "admin@example.com", "forgotten-1", "admin@example.com")
	if err != nil {
		t.Fatal(err)
	}
	sess, _, _ := auth.CreateSession(ctx, u.ID, time.Hour)

	if err := commands.ResetPasswordFrom(ctx, "nobody@example.com", strings.NewReader("whatever-123\n")); err == nil {
		t.Fatal("reset for unknown email succeeded")
	}
	if err := commands.ResetPasswordFrom(ctx, "Admin@Example.com", strings.NewReader("short\n")); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := auth.Authenticate(ctx, "admin@example.com", "forgotten-1"); err != nil {
		t.Fatalf("rejected reset changed the password: %v", err)
	}

	if err := commands.ResetPasswordFrom(ctx, "Admin@Example.com", strings.NewReader("brand-new-pass\r\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Authenticate(ctx, "admin@example.com", "brand-new-pass"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	if _, err := auth.Authenticate(ctx, "admin@example.com", "forgotten-1"); !errors.Is(err, auth.ErrInvalidLogin) {
		t.Fatalf("old password still works: %v", err)
	}
	if _, err := auth.UserForSession(ctx, sess); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("old session survived reset: %v", err)
	}
}
