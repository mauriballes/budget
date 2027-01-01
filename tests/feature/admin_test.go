package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/internal/auth"
	"app/tests"
)

func TestAdminEmailAloneDecidesWhoIsAdmin(t *testing.T) {
	for name, tc := range map[string]struct {
		adminEmail string
		admin      bool
	}{
		"named":             {" Boss@Example.com ", true},
		"someone else":      {"other@example.com", false},
		"empty":             {"", false},
		"lookalike address": {"boſs@example.com", false},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAIL": tc.adminEmail}))
			boss := member(t, client.Context(), "boss@example.com")
			if !tc.admin {
				for _, path := range []string{"/admin", "/admin/platform", "/v1/admin/users"} {
					client.ActingAs(boss).Get(path).AssertStatus(404)
				}
				client.ActingAs(boss).Get("/").AssertProp("auth.user.is_admin", false)
				return
			}
			client.ActingAs(boss).Get("/").AssertProp("auth.user.is_admin", true)
			client.ActingAs(boss).Get("/admin").AssertOK().AssertInertia("Admin/Users").AssertPropMissing("budget").AssertPropMissing("accounts")
			client.ActingAs(boss).Get("/admin/platform").AssertOK().AssertInertia("Admin/Platform").
				AssertProp("registrationOpen", true).AssertProp("jev", false).AssertProp("lastBackup", nil)
		})
	}
}

func TestRegisteringTheAdminEmailWaitsForApproval(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAIL": "boss@example.com"}))
	client.From("/login").Post("/register", url.Values{"email": {"boss@example.com"}, "password": {"password1"}}).AssertRedirect("/login")
	u, err := auth.ByEmail(client.Context(), "boss@example.com")
	if err != nil || u.Status != "pending" {
		t.Fatalf("registered admin email = %+v, %v; want pending", u, err)
	}
	client.Get("/admin").AssertRedirect("/login")
}

func TestAdminSuspendsOthersButNeverThemselves(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAIL": "boss@example.com"}))
	ctx := client.Context()
	boss, bob := member(t, ctx, "boss@example.com"), member(t, ctx, "bob@example.com")
	status := func(id int64) string {
		t.Helper()
		u, err := auth.ByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return u.Status
	}
	token, _, err := auth.CreateToken(ctx, bob.ID, budgetOf(t, ctx, bob), "puck", auth.PermissionNotes)
	if err != nil {
		t.Fatal(err)
	}

	suspend := fmt.Sprintf("/admin/users/%d/suspend", bob.ID)
	client.ActingAs(bob).Post(fmt.Sprintf("/admin/users/%d/suspend", boss.ID), nil).AssertStatus(404)
	client.ActingAs(boss).From("/admin").Post(suspend, nil).AssertRedirect("/admin")
	if _, err := auth.Authenticate(ctx, bob.Email, "password1"); err != auth.ErrSuspended {
		t.Fatalf("suspended sign-in: %v", err)
	}
	if _, _, err := auth.UserForToken(ctx, token); err != auth.ErrUnauthorized {
		t.Fatalf("suspended user's token: %v", err)
	}
	client.ActingAs(boss).From("/admin").Delete(suspend).AssertRedirect("/admin")
	if got := status(bob.ID); got != "active" {
		t.Fatalf("restored status = %s", got)
	}

	for _, action := range []string{"suspend", "reject"} {
		client.ActingAs(boss).From("/admin").Post(fmt.Sprintf("/admin/users/%d/%s", boss.ID, action), nil).AssertInvalid("user")
	}
	client.ActingAs(boss).PostJSON(fmt.Sprintf("/v1/admin/users/%d/reject", boss.ID), nil).AssertStatus(400)
	if got := status(boss.ID); got != "active" {
		t.Fatalf("admin's own status = %s", got)
	}
}
