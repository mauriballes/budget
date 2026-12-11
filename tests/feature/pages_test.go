package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/internal/auth"
	"app/internal/ledger"
	"app/models"
	"app/tests"
)

func member(t *testing.T, ctx context.Context, email string) *models.User {
	t.Helper()
	u, err := auth.Register(ctx, email, "password1", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.SetStatus(ctx, u.ID, "active"); err != nil {
		t.Fatal(err)
	}
	u.Status = "active"
	return &models.User{ID: u.ID, Email: u.Email, Password: u.PasswordHash, Status: u.Status, IsAdmin: u.IsAdmin}
}

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"/", "/inbox", "/accounts", "/settings", "/admin"} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestRedirectsKeepHTTPSOnlyBehindTrustedProxies(t *testing.T) {
	caddy := func(client *laraveltest.Client) *laraveltest.Client {
		return client.WithIP("203.0.113.40").WithHeader("X-Forwarded-Proto", "https").WithoutRedirects()
	}

	caddy(tests.New(t)).Get("/").AssertHeader("Location", "http://example.com/login")

	trusting := caddy(tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "10.0.0.0/8, *"})))
	trusting.Get("/").AssertHeader("Location", "https://example.com/login")

	listed := caddy(tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "10.0.0.1,203.0.113.40"})))
	listed.Get("/").AssertHeader("Location", "https://example.com/login")
}

func TestPagesShowOnlyTheSignedInUsersData(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	acct, err := ledger.CreateAccount(ctx, alice.ID, "Wallet", "cash", "BOB", 5000, "2026-11-01")
	if err != nil {
		t.Fatal(err)
	}
	amount, currency := int64(4000), "BOB"
	draft, err := ledger.InsertDraft(ctx, alice.ID, "almuerzo 40 bs", &amount, &currency, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(alice).Get(fmt.Sprintf("/accounts/%d", acct.ID)).
		AssertOK().
		AssertInertia("Accounts/Show").
		AssertProp("account.name", "Wallet").
		AssertProp("account.balance", 5000).
		AssertProp("inboxCount", 1)

	client.ActingAs(bob).Get(fmt.Sprintf("/accounts/%d", acct.ID)).AssertStatus(404)
	client.ActingAs(bob).Get(fmt.Sprintf("/inbox/%d", draft.ID)).AssertStatus(404)
	client.ActingAs(bob).Get("/inbox").AssertOK().AssertInertia("Inbox/Index").AssertProp("drafts", []any{}).AssertProp("inboxCount", 0)
	client.ActingAs(bob).Get("/admin").AssertStatus(403)
}

func TestACrossCurrencyCoverIsRejectedOnTheForm(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	group, err := ledger.CreateGroup(ctx, alice.ID, "Everyday")
	if err != nil {
		t.Fatal(err)
	}
	food, _ := ledger.CreateCategory(ctx, alice.ID, group.ID, "Food", "BOB")
	fun, _ := ledger.CreateCategory(ctx, alice.ID, group.ID, "Fun", "USD")

	client.ActingAs(alice).
		From("/inbox").
		Post("/covers", url.Values{"from_category_id": {strconv.FormatInt(fun.ID, 10)}, "to_category_id": {strconv.FormatInt(food.ID, 10)}, "month": {"2026-11"}, "amount": {"100"}}).
		AssertRedirect("/inbox").
		AssertInvalidMessage("from_category_id", "cover must be same currency")
}
