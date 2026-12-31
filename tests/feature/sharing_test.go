package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/auth"
	"app/internal/ledger"
	"app/models"
	"app/tests"
)

func share(t *testing.T, ctx context.Context, owner, guest *models.User, budgetID int64, access string) {
	t.Helper()
	token, err := ledger.Invite(ctx, owner.ID, budgetID, guest.Email, access)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.AcceptInvitation(ctx, guest.ID, token); err != nil {
		t.Fatal(err)
	}
}

func TestAViewerReadsEverythingAndWritesNothing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	home := budgetOf(t, ctx, alice)
	budgetOf(t, ctx, bob)
	wallet, _ := ledger.CreateAccount(ctx, home, "Wallet", "cash", "BOB", 5000, "2026-11-01")
	bank, _ := ledger.CreateAccount(ctx, home, "Bank", "checking", "BOB", 5000, "2026-11-01")
	group, _ := ledger.CreateGroup(ctx, home, "Everyday")
	food, _ := ledger.CreateCategory(ctx, home, group.ID, "Food", "BOB")
	fun, _ := ledger.CreateCategory(ctx, home, group.ID, "Fun", "BOB")
	spend, _ := ledger.AddTransaction(ctx, home, ledger.Transaction{AccountID: wallet.ID, CategoryID: &food.ID, Amount: -100, Date: "2026-11-02"})
	amount, currency := int64(100), "BOB"
	draft, _ := ledger.InsertDraft(ctx, home, "pan 1 bs", &amount, &currency, nil, nil, nil)
	share(t, ctx, alice, bob, home, ledger.AccessView)

	viewer := client.ActingAs(bob).WithSession(map[string]any{"budget_id": home})
	for _, path := range []string{"/", "/inbox", fmt.Sprintf("/inbox/%d", draft.ID), "/accounts", fmt.Sprintf("/accounts/%d", wallet.ID), "/settings"} {
		viewer.Get(path).AssertOK().AssertProp("budget.id", home).AssertProp("budget.access", "view")
	}
	viewer.Get("/settings").AssertPropMissing("members").AssertPropMissing("invitations")

	snapshot := func() string {
		plan, err := ledger.MonthPlan(ctx, home, "2026-11")
		if err != nil {
			t.Fatal(err)
		}
		accounts, _ := ledger.ListAccounts(ctx, home)
		drafts, _ := ledger.ListDrafts(ctx, home)
		tokens, _ := auth.ListTokens(ctx, bob.ID)
		return fmt.Sprintf("%+v %+v %d %d", plan, accounts, len(drafts), len(tokens))
	}
	before := snapshot()
	body := url.Values{
		"account_id": {itoa(wallet.ID)}, "category_id": {itoa(food.ID)}, "amount": {"100"}, "month": {"2026-11"}, "date": {"2026-11-03"},
		"from_category_id": {itoa(food.ID)}, "to_category_id": {itoa(fun.ID)}, "from_account_id": {itoa(wallet.ID)}, "to_account_id": {itoa(bank.ID)},
		"name": {"Changed"}, "group_id": {itoa(group.ID)}, "currency": {"BOB"}, "type": {"cash"}, "balance": {"1"}, "permission": {"full"},
	}
	for _, route := range []string{
		"POST /assignments", "POST /covers", fmt.Sprintf("DELETE /inbox/%d", draft.ID), fmt.Sprintf("POST /inbox/%d/confirm", draft.ID),
		"POST /accounts", fmt.Sprintf("PATCH /accounts/%d", wallet.ID), fmt.Sprintf("POST /accounts/%d/reconcile", wallet.ID),
		"POST /transactions", fmt.Sprintf("PATCH /transactions/%d", spend.ID), fmt.Sprintf("DELETE /transactions/%d", spend.ID), "POST /transfers",
		"POST /category-groups", fmt.Sprintf("PATCH /category-groups/%d", group.ID), "POST /categories", fmt.Sprintf("PATCH /categories/%d", food.ID),
		"POST /tokens",
	} {
		method, path, _ := strings.Cut(route, " ")
		from := viewer.From("/")
		switch method {
		case "POST":
			from.Post(path, body).AssertInvalidMessage("budget", "you can only view this budget")
		case "PATCH":
			from.Patch(path, body).AssertInvalidMessage("budget", "you can only view this budget")
		case "DELETE":
			from.Delete(path).AssertInvalidMessage("budget", "you can only view this budget")
		}
	}
	plain, _, err := auth.CreateToken(ctx, bob.ID, home, "left over", auth.PermissionFull)
	if err != nil {
		t.Fatal(err)
	}
	before = strings.TrimSuffix(before, "0") + "1"
	agent := client.WithToken(plain)
	agent.Get("/v1/plan").AssertOK()
	for path, values := range map[string]map[string]any{
		"/v1/notes":           {"text": "pan 1 bs"},
		"/v1/accounts":        {"name": "X", "type": "cash", "currency": "BOB"},
		"/v1/category-groups": {"name": "X"},
		"/v1/assign":          {"category_id": food.ID, "month": "2026-11", "amount": 100},
	} {
		agent.PostJSON(path, values).AssertStatus(403)
	}
	agent.PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "add_note", "arguments": map[string]any{"text": "pan 1 bs"}}}).AssertOK().AssertSee("shared for viewing only")
	if after := snapshot(); after != before {
		t.Fatalf("a viewer changed the budget:\n%s\n%s", before, after)
	}

	if err := ledger.SetMemberAccess(ctx, alice.ID, home, bob.ID, ledger.AccessEdit); err != nil {
		t.Fatal(err)
	}
	viewer.From("/").Post("/category-groups", url.Values{"name": {"Bob's"}}).AssertRedirect("/")
	agent.PostJSON("/v1/notes", map[string]any{"text": "pan 1 bs"}).AssertStatus(201)
	if drafts, _ := ledger.ListDrafts(ctx, home); len(drafts) != 2 {
		t.Fatalf("an editor's agent note did not reach the shared inbox: %+v", drafts)
	}
}

func TestOnlyTheOwnerManagesSharing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob, carol, eve := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com"), member(t, ctx, "carol@example.com"), member(t, ctx, "eve@example.com")
	home, bobs := budgetOf(t, ctx, alice), budgetOf(t, ctx, bob)
	share(t, ctx, alice, bob, home, ledger.AccessEdit)
	share(t, ctx, alice, carol, home, ledger.AccessView)

	editor := client.ActingAs(bob).WithSession(map[string]any{"budget_id": home}).From("/settings")
	editor.Post("/invitations", url.Values{"email": {"eve@example.com"}, "access": {"edit"}}).AssertInvalidMessage("email", "only the owner can manage sharing")
	editor.Patch(fmt.Sprintf("/members/%d", carol.ID), url.Values{"access": {"edit"}}).AssertInvalidMessage("access", "only the owner can manage sharing")
	editor.Delete(fmt.Sprintf("/members/%d", carol.ID)).AssertInvalidMessage("member", "only the owner can manage sharing")
	editor.Patch(fmt.Sprintf("/budgets/%d", home), url.Values{"name": {"Bob's"}}).AssertInvalidMessage("name", "not found")
	if _, err := ledger.Invite(ctx, eve.ID, home, "x@example.com", "edit"); !errors.Is(err, ledger.ErrNotFound) {
		t.Fatalf("an outsider invited someone: %v", err)
	}
	for email, want := range map[string]string{"ALICE@example.com": "already own", "Bob@example.com": "already has access", "nope": "valid email"} {
		if _, err := ledger.Invite(ctx, alice.ID, home, email, "view"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("invite %s: %v, want %q", email, err, want)
		}
	}

	shared, _, _ := auth.CreateToken(ctx, bob.ID, home, "shared", auth.PermissionFull)
	own, _, _ := auth.CreateToken(ctx, bob.ID, bobs, "own", auth.PermissionFull)
	client.ActingAs(alice).From("/settings").Delete(fmt.Sprintf("/members/%d", bob.ID)).AssertRedirect("/settings")
	client.WithToken(shared).Get("/v1/plan").AssertStatus(401)
	client.WithToken(own).Get("/v1/plan").AssertOK()
	editor.Get("/").AssertProp("budget.id", bobs)

	leaver := client.ActingAs(carol).WithSession(map[string]any{"budget_id": home})
	leaver.Delete(fmt.Sprintf("/members/%d", carol.ID)).AssertRedirect("/")
	leaver.Get("/").AssertProp("budget.access", "owner")
	if members, _ := ledger.ListMembers(ctx, home); len(members) != 0 {
		t.Fatalf("members left: %+v", members)
	}
}

func TestInvitationsWorkOnceForTheirEmailEvenWithRegistrationClosed(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"REGISTRATION_DISABLED": "true", "ADMIN_EMAIL": "boss@example.com"}))
	ctx := client.Context()
	alice, eve := member(t, ctx, "alice@example.com"), member(t, ctx, "eve@example.com")
	home := budgetOf(t, ctx, alice)
	invite := func(email string) string {
		t.Helper()
		token, err := ledger.Invite(ctx, alice.ID, home, email, "view")
		if err != nil {
			t.Fatal(err)
		}
		return "/join/" + token
	}
	password := url.Values{"password": {"password1"}}
	refused := func(link, field, message string) {
		t.Helper()
		client.From(link).Post(link, password).AssertInvalidMessage(field, message)
	}
	gone := "this invitation is no longer valid"

	replaced, link := invite("new@example.com"), invite("new@example.com")
	refused(replaced, "password", gone)
	client.ActingAs(eve).From(link).Post(link, nil).AssertInvalidMessage("invitation", "this invitation is for new@example.com")
	client.From(link).Post(link, url.Values{"password": {"short"}}).AssertInvalid("password")
	client.Get(link).AssertOK().AssertProp("invitation.email", "new@example.com").AssertProp("hasAccount", false)

	guest := client.WithSession(map[string]any{})
	guest.Post(link, password).AssertRedirect("/")
	guest.Get("/").AssertProp("auth.user.email", "new@example.com").AssertProp("auth.user.is_admin", false).AssertProp("budget.id", home).AssertProp("budget.access", "view")
	joined, err := auth.ByEmail(ctx, "new@example.com")
	if err != nil || joined.Status != "active" {
		t.Fatalf("joined user: %v %+v", err, joined)
	}
	if first := budgetOf(t, ctx, &models.User{ID: joined.ID}); first != home {
		t.Fatalf("a new sign-in opens budget %d, want the shared one %d", first, home)
	}
	guest.Post("/logout", nil)
	refused(link, "password", gone)

	boss := invite("boss@example.com")
	client.WithSession(map[string]any{}).Post(boss, password).AssertRedirect("/")
	if u, _ := auth.ByEmail(ctx, "boss@example.com"); u == nil || u.IsAdmin {
		t.Fatalf("an invitation made an admin: %+v", u)
	}
	client.Post("/logout", nil)

	rejected := member(t, ctx, "rejected@example.com")
	auth.SetStatus(ctx, rejected.ID, "rejected")
	refused(invite("rejected@example.com"), "password", "An admin rejected your account.")
	eves := invite("eve@example.com")
	client.From(eves).Post(eves, url.Values{"password": {"wrong-password"}}).AssertInvalidMessage("password", "Wrong email or password.")

	invitations, _ := ledger.ListInvitations(ctx, home)
	for _, i := range invitations {
		if i.Email == "eve@example.com" {
			client.ActingAs(alice).From("/settings").Delete(fmt.Sprintf("/invitations/%d", i.ID)).AssertRedirect("/settings")
		}
	}
	refused(eves, "password", gone)
	expired := invite("late@example.com")
	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE budget_invitations SET expires_at = '2026-01-01T00:00:00Z' WHERE email = 'late@example.com'`); err != nil {
		t.Fatal(err)
	}
	refused(expired, "password", gone)
	if _, err := auth.ByEmail(ctx, "late@example.com"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("a dead invitation created an account: %v", err)
	}
}
