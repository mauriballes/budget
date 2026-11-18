package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/db"
)

func TestResetPassword(t *testing.T) {
	conn, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store := &auth.Store{DB: conn, AdminEmail: "admin@example.com"}
	u, err := store.Register("admin@example.com", "forgotten-1")
	if err != nil {
		t.Fatal(err)
	}
	sess, _, _ := store.CreateSession(u.ID, time.Hour)

	if err := resetPassword(conn, "nobody@example.com", strings.NewReader("whatever-123\n")); err == nil {
		t.Fatal("reset for unknown email succeeded")
	}
	if err := resetPassword(conn, "Admin@Example.com", strings.NewReader("short\n")); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := store.Authenticate("admin@example.com", "forgotten-1"); err != nil {
		t.Fatalf("rejected reset changed the password: %v", err)
	}

	if err := resetPassword(conn, "Admin@Example.com", strings.NewReader("brand-new-pass\r\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Authenticate("admin@example.com", "brand-new-pass"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	if _, err := store.Authenticate("admin@example.com", "forgotten-1"); !errors.Is(err, auth.ErrInvalidLogin) {
		t.Fatalf("old password still works: %v", err)
	}
	if _, err := store.UserForSession(sess); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("old session survived reset: %v", err)
	}
}
