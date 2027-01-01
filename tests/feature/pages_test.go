package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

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

func budgetOf(t *testing.T, ctx context.Context, user *models.User) int64 {
	t.Helper()
	budget, err := ledger.FirstBudget(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return budget.ID
}

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"/", "/inbox", "/accounts", "/settings", "/reflect", "/year-plan", "/rebalance", "/admin"} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestDisabledRegistrationRefusesNewAccountsButNotSignIn(t *testing.T) {
	open := tests.New(t)
	open.Get("/login").AssertOK().AssertProp("canRegister", true)
	open.From("/login").Post("/register", url.Values{"email": {"new@example.com"}, "password": {"password1"}})
	if _, err := auth.ByEmail(open.Context(), "new@example.com"); err != nil {
		t.Fatalf("register while open: %v", err)
	}

	closed := tests.New(t, laraveltest.Env(map[string]string{"REGISTRATION_DISABLED": "true", "ADMIN_EMAIL": "new@example.com"}))
	member(t, closed.Context(), "alice@example.com")
	closed.Get("/login").AssertOK().AssertProp("canRegister", false)
	closed.From("/login").Post("/register", url.Values{"email": {"new@example.com"}, "password": {"password1"}}).AssertInvalidMessage("email", "registration is closed")
	closed.PostJSON("/v1/auth/register", map[string]string{"email": "new@example.com", "password": "password1"}).AssertStatus(403)
	if _, err := auth.ByEmail(closed.Context(), "new@example.com"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("register while closed: %v, want no account", err)
	}
	closed.From("/login").Post("/login", url.Values{"email": {"alice@example.com"}, "password": {"password1"}}).AssertRedirect("/")
}

func TestTheAdminIsSignedInAfterRegistering(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAIL": "boss@example.com"})).WithSession(map[string]any{}).WithoutRedirects()
	client.From("/login").Post("/register", url.Values{"email": {"boss@example.com"}, "password": {"password1"}}).AssertRedirect("/")
	client.Get("/").AssertOK().AssertProp("auth.user.email", "boss@example.com").AssertProp("auth.user.is_admin", true)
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
	acct, err := ledger.CreateAccount(ctx, budgetOf(t, ctx, alice), "Wallet", "cash", "BOB", 5000, "2026-11-01")
	if err != nil {
		t.Fatal(err)
	}
	amount, currency := int64(4000), "BOB"
	draft, err := ledger.InsertDraft(ctx, budgetOf(t, ctx, alice), "almuerzo 40 bs", &amount, &currency, nil, nil, nil)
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

func TestPlanActivityListsOneCategorysMonth(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	wallet, _ := ledger.CreateAccount(ctx, budgetOf(t, ctx, alice), "Wallet", "cash", "BOB", 100000, "2026-11-01")
	bank, _ := ledger.CreateAccount(ctx, budgetOf(t, ctx, alice), "Bank", "checking", "BOB", 100000, "2026-11-01")
	group, _ := ledger.CreateGroup(ctx, budgetOf(t, ctx, alice), "Everyday")
	food, _ := ledger.CreateCategory(ctx, budgetOf(t, ctx, alice), group.ID, "Food", "BOB")
	fun, _ := ledger.CreateCategory(ctx, budgetOf(t, ctx, alice), group.ID, "Fun", "BOB")
	for _, spend := range []ledger.Transaction{
		{AccountID: wallet.ID, CategoryID: &food.ID, Amount: -100, Date: "2026-10-31", Payee: "October"},
		{AccountID: wallet.ID, CategoryID: &food.ID, Amount: -200, Date: "2026-11-01", Payee: "First day"},
		{AccountID: bank.ID, CategoryID: &food.ID, Amount: -300, Date: "2026-11-30", Payee: "Last day"},
		{AccountID: wallet.ID, CategoryID: &food.ID, Amount: -400, Date: "2026-12-01", Payee: "December"},
		{AccountID: wallet.ID, CategoryID: &fun.ID, Amount: -500, Date: "2026-11-15", Payee: "Cinema"},
	} {
		if _, err := ledger.AddTransaction(ctx, budgetOf(t, ctx, alice), spend); err != nil {
			t.Fatal(err)
		}
	}
	reload := func(user *models.User) *webtest.Response {
		return client.ActingAs(user).
			WithHeader("X-Inertia-Partial-Component", "Plan").
			WithHeader("X-Inertia-Partial-Data", "activity").
			Get(fmt.Sprintf("/?month=2026-11&activity=%d", food.ID)).
			AssertOK()
	}

	reload(alice).
		AssertProp("activity.category_id", food.ID).
		AssertProp("activity.transactions.0.payee", "Last day").
		AssertProp("activity.transactions.0.account_id", bank.ID).
		AssertProp("activity.transactions.1.payee", "First day").
		AssertPropMissing("activity.transactions.2")
	reload(bob).AssertProp("activity.transactions", []any{})
}

func TestDuePaymentsAreTheOnesStillMissingMoney(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	bank, _ := ledger.CreateAccount(ctx, budgetOf(t, ctx, alice), "Bank", "checking", "BOB", 100000, "2026-11-01")
	group, _ := ledger.CreateGroup(ctx, budgetOf(t, ctx, alice), "Bills")
	bill := func(name string, dueDay int64, assigned map[string]int64) *ledger.Category {
		c, err := ledger.CreateCategory(ctx, budgetOf(t, ctx, alice), group.ID, name, "BOB")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ledger.UpdateCategory(ctx, budgetOf(t, ctx, alice), c.ID, ledger.CategoryEdit{GroupID: group.ID, Name: name, Target: 5000, DueDay: dueDay}); err != nil {
			t.Fatal(err)
		}
		for month, amount := range assigned {
			if err := ledger.Assign(ctx, budgetOf(t, ctx, alice), c.ID, month, amount); err != nil {
				t.Fatal(err)
			}
		}
		return c
	}
	loan := bill("Loan", 20, nil)
	if _, err := ledger.AddTransaction(ctx, budgetOf(t, ctx, alice), ledger.Transaction{AccountID: bank.ID, CategoryID: &loan.ID, Amount: -5000, Date: "2026-12-19"}); err != nil {
		t.Fatal(err)
	}
	bill("Funded", 20, map[string]int64{"2026-12": 5000})
	bill("Partly", 21, map[string]int64{"2026-12": 4999})
	bill("Funded last month", 28, map[string]int64{"2026-11": 5000})
	bill("Month end", 31, nil)
	bill("Pets", 1, map[string]int64{"2026-12": 5000})
	bill("Ahead", 2, map[string]int64{"2026-12": 5000, "2027-01": 5000})
	bill("Seventh day", 5, map[string]int64{"2026-12": 5000})
	bill("Eighth day", 6, map[string]int64{"2026-12": 5000})
	bill("No due day", 0, nil)
	hidden := bill("Hidden", 20, nil)
	if err := ledger.SetCategoryHidden(ctx, budgetOf(t, ctx, alice), hidden.ID, true); err != nil {
		t.Fatal(err)
	}

	lateOnThe29thInLaPaz := time.Date(2026, 12, 30, 3, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		budget int64
		today  time.Time
		want   string
	}{
		{budgetOf(t, ctx, alice), lateOnThe29thInLaPaz, "[2026-12-20 Loan 5000 2026-12-21 Partly 1 2026-12-28 Funded last month 5000 2026-12-31 Month end 5000 2027-01-01 Pets 5000 2027-01-05 Seventh day 5000]"},
		{budgetOf(t, ctx, alice), time.Date(2027, 2, 21, 12, 0, 0, 0, time.UTC), "[2027-02-01 Pets 5000 2027-02-02 Ahead 5000 2027-02-05 Seventh day 5000 2027-02-06 Eighth day 5000 2027-02-20 Loan 5000 2027-02-20 Funded 5000 2027-02-21 Partly 5000 2027-02-28 Funded last month 5000 2027-02-28 Month end 5000]"},
		{budgetOf(t, ctx, bob), lateOnThe29thInLaPaz, "[]"},
	} {
		due, err := ledger.DuePayments(ctx, tc.budget, tc.today)
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, p := range due {
			got = append(got, fmt.Sprintf("%s %s %d", p.Date, p.Name, p.Missing))
		}
		if fmt.Sprint(got) != tc.want {
			t.Errorf("on %s budget %d has due\n%v, want\n%s", tc.today, tc.budget, got, tc.want)
		}
	}
	client.ActingAs(bob).Get("/").AssertOK().AssertProp("due", []any{})
}

func TestACrossCurrencyCoverIsRejectedOnTheForm(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	group, err := ledger.CreateGroup(ctx, budgetOf(t, ctx, alice), "Everyday")
	if err != nil {
		t.Fatal(err)
	}
	food, _ := ledger.CreateCategory(ctx, budgetOf(t, ctx, alice), group.ID, "Food", "BOB")
	fun, _ := ledger.CreateCategory(ctx, budgetOf(t, ctx, alice), group.ID, "Fun", "USD")

	client.ActingAs(alice).
		From("/inbox").
		Post("/covers", url.Values{"from_category_id": {strconv.FormatInt(fun.ID, 10)}, "to_category_id": {strconv.FormatInt(food.ID, 10)}, "month": {"2026-11"}, "amount": {"100"}}).
		AssertRedirect("/inbox").
		AssertInvalidMessage("from_category_id", "cover must be same currency")
}

func TestEditingATransactionMovesItToAnotherAccount(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	checking, _ := ledger.CreateAccount(ctx, budgetOf(t, ctx, alice), "Checking", "checking", "BOB", 100000, "2026-11-01")
	wallet, _ := ledger.CreateAccount(ctx, budgetOf(t, ctx, alice), "Wallet", "cash", "BOB", 20000, "2026-11-01")
	dollars, _ := ledger.CreateAccount(ctx, budgetOf(t, ctx, alice), "Dollars", "savings", "USD", 5000, "2026-11-01")
	group, _ := ledger.CreateGroup(ctx, budgetOf(t, ctx, alice), "Everyday")
	food, _ := ledger.CreateCategory(ctx, budgetOf(t, ctx, alice), group.ID, "Food", "BOB")
	fun, _ := ledger.CreateCategory(ctx, budgetOf(t, ctx, alice), group.ID, "Fun", "BOB")
	spend, err := ledger.AddTransaction(ctx, budgetOf(t, ctx, alice), ledger.Transaction{AccountID: checking.ID, CategoryID: &food.ID, Amount: -4000, Date: "2026-11-05", Payee: "Lunch"})
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/transactions/%d", spend.ID)
	edit := func(accountID, categoryID int64, amount string) url.Values {
		return url.Values{
			"account_id":  {strconv.FormatInt(accountID, 10)},
			"category_id": {strconv.FormatInt(categoryID, 10)},
			"amount":      {amount},
			"date":        {"2026-11-07"},
			"payee":       {"Cinema"},
			"memo":        {"with friends"},
		}
	}

	client.ActingAs(bob).From("/accounts").Patch(path, edit(wallet.ID, fun.ID, "-5000")).
		AssertInvalidMessage("amount", "not found")

	client.ActingAs(alice).From("/accounts").Patch(path, edit(dollars.ID, fun.ID, "-5000")).
		AssertInvalidMessage("amount", "transaction currency must match account")

	client.ActingAs(alice).From(fmt.Sprintf("/accounts/%d", checking.ID)).Patch(path, edit(wallet.ID, fun.ID, "-5000")).
		AssertRedirect(fmt.Sprintf("/accounts/%d", checking.ID))

	for id, want := range map[int64]int64{checking.ID: 100000, wallet.ID: 15000} {
		a, err := ledger.GetAccount(ctx, budgetOf(t, ctx, alice), id)
		if err != nil {
			t.Fatal(err)
		}
		if a.Balance != want {
			t.Errorf("%s balance = %d, want %d", a.Name, a.Balance, want)
		}
	}
	moved, _ := ledger.ListTransactions(ctx, budgetOf(t, ctx, alice), wallet.ID)
	last := moved[len(moved)-1]
	if last.ID != spend.ID || *last.CategoryID != fun.ID || last.Date != "2026-11-07" || last.Payee != "Cinema" || last.Memo != "with friends" || last.Kind != "outflow" {
		t.Errorf("edited transaction = %+v", last)
	}
	if avail, _ := ledger.CategoryAvailable(ctx, budgetOf(t, ctx, alice), food.ID, "2026-11"); avail != 0 {
		t.Errorf("Food available = %d, want 0 after the spend moved to Fun", avail)
	}

	if err := ledger.Transfer(ctx, budgetOf(t, ctx, alice), checking.ID, wallet.ID, 1000, "2026-11-08", ""); err != nil {
		t.Fatal(err)
	}
	rows, _ := ledger.ListTransactions(ctx, budgetOf(t, ctx, alice), checking.ID)
	transfer := rows[len(rows)-1]
	client.ActingAs(alice).From("/accounts").Patch(fmt.Sprintf("/transactions/%d", transfer.ID), edit(checking.ID, fun.ID, "-2000")).
		AssertInvalidMessage("amount", "transfers and reconciliations can't be changed")
	client.ActingAs(alice).From("/accounts").Delete(fmt.Sprintf("/transactions/%d", transfer.ID)).
		AssertInvalidMessage("amount", "transfers and reconciliations can't be changed")

	client.ActingAs(bob).From("/accounts").Delete(path).AssertInvalidMessage("amount", "not found")
	client.ActingAs(alice).From("/accounts").Delete(path).AssertRedirect("/accounts")
	if w, _ := ledger.GetAccount(ctx, budgetOf(t, ctx, alice), wallet.ID); w.Balance != 21000 {
		t.Errorf("Wallet balance = %d, want 21000 after deleting the spend", w.Balance)
	}
	if avail, _ := ledger.CategoryAvailable(ctx, budgetOf(t, ctx, alice), fun.ID, "2026-11"); avail != 0 {
		t.Errorf("Fun available = %d, want 0 after deleting the spend", avail)
	}
	client.ActingAs(alice).From("/accounts").Delete(path).AssertInvalidMessage("amount", "not found")
}
