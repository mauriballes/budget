package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/internal/auth"
	"app/internal/jev"
	"app/internal/ledger"
	"app/tests"
)

func TestEachBudgetHasItsOwnLedger(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	home := budgetOf(t, ctx, alice)
	wallet, err := ledger.CreateAccount(ctx, home, "Wallet", "cash", "BOB", 5000, "2026-11-01")
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(alice)
	as.Get("/").AssertProp("budget.name", "My budget").AssertProp("readyToAssign.0.amount", 5000)

	as.From("/").Post("/budgets", url.Values{"name": {"  "}}).AssertInvalidMessage("name", "name is required")
	as.Post("/budgets", url.Values{"name": {"Shop"}}).AssertRedirect("/")
	budgets, err := ledger.ListBudgets(ctx, alice.ID)
	if err != nil || len(budgets) != 2 {
		t.Fatalf("budgets: %v %+v", err, budgets)
	}
	shop := budgets[1]
	as.Get("/").AssertProp("budget.name", "Shop").AssertProp("accounts", []any{}).AssertProp("readyToAssign.0.amount", 0)
	as.Get(fmt.Sprintf("/accounts/%d", wallet.ID)).AssertStatus(404)

	group, _ := ledger.CreateGroup(ctx, home, "Everyday")
	if _, err := ledger.CreateCategory(ctx, shop.ID, group.ID, "Food", "BOB"); err == nil {
		t.Fatal("a category joined another budget's group")
	}
	till, _ := ledger.CreateAccount(ctx, shop.ID, "Till", "cash", "BOB", 700, "2026-11-01")
	if err := ledger.Transfer(ctx, shop.ID, till.ID, wallet.ID, 100, "2026-11-02", ""); err == nil {
		t.Fatal("a transfer crossed budgets")
	}

	as.From("/settings").Patch(fmt.Sprintf("/budgets/%d", shop.ID), url.Values{"name": {"Corner shop"}}).AssertRedirect("/settings")
	as.Get("/").AssertProp("budget.name", "Corner shop").AssertProp("readyToAssign.0.amount", 700)
	as.Put("/current-budget", url.Values{"budget_id": {itoa(home)}}).AssertRedirect("/")
	as.Get("/").AssertProp("budget.name", "My budget").AssertProp("readyToAssign.0.amount", 5000)

	other := client.ActingAs(bob)
	other.From("/").Put("/current-budget", url.Values{"budget_id": {itoa(shop.ID)}}).AssertInvalidMessage("budget_id", "not found")
	other.From("/").Patch(fmt.Sprintf("/budgets/%d", shop.ID), url.Values{"name": {"Mine"}}).AssertInvalidMessage("name", "not found")
	other.WithSession(map[string]any{"budget_id": shop.ID}).Get("/").AssertProp("budget.id", budgetOf(t, ctx, bob)).AssertProp("accounts", []any{})
}

func TestAPageShowingAnotherBudgetCannotWrite(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	home := budgetOf(t, ctx, alice)
	as := client.ActingAs(alice)
	as.Post("/budgets", url.Values{"name": {"Shop"}})
	budgets, _ := ledger.ListBudgets(ctx, alice.ID)
	shop := budgets[1].ID
	group := url.Values{"name": {"Everyday"}}

	as.WithHeader("X-Inertia", "true").WithHeader("X-Budget", itoa(home)).Post("/category-groups", group).AssertStatus(409)
	for _, budget := range []int64{home, shop} {
		if has, _ := ledger.HasData(ctx, budget); has {
			t.Fatalf("the stale page wrote to budget %d", budget)
		}
	}
	as.From("/settings").WithHeader("X-Budget", itoa(shop)).Post("/category-groups", group).AssertRedirect("/settings")
	if has, _ := ledger.HasData(ctx, shop); !has {
		t.Fatal("the current page could not write")
	}
}

func TestATokenStaysInTheBudgetItWasCreatedIn(t *testing.T) {
	ts, app := setupApp(t, jev.Fake{})
	admin := loginAdmin(t, ts)
	ctx := app.Context(t.Context())
	owner, err := auth.ByEmail(ctx, "admin@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.CreateBudget(ctx, owner.ID, "Unused"); err != nil {
		t.Fatal(err)
	}
	shop, err := ledger.CreateBudget(ctx, owner.ID, "Shop")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.CreateToken(ctx, owner.ID, shop.ID, "till", auth.PermissionFull)
	if err != nil {
		t.Fatal(err)
	}
	bearer := map[string]string{"Authorization": "Bearer " + token}

	if st := admin.json("POST", "/v1/notes", map[string]string{"text": "bolsas 10 bs"}, bearer, nil); st != 201 {
		t.Fatalf("note %d", st)
	}
	if st := admin.json("POST", "/v1/accounts", map[string]any{"name": "Till", "type": "cash", "currency": "BOB", "starting_balance": 700}, bearer, nil); st != 201 {
		t.Fatalf("account %d", st)
	}
	for _, tc := range []struct {
		headers map[string]string
		want    int
	}{{bearer, 1}, {nil, 0}} {
		for _, path := range []string{"/v1/drafts", "/v1/accounts"} {
			var rows []map[string]any
			admin.json("GET", path, nil, tc.headers, &rows)
			if len(rows) != tc.want {
				t.Errorf("%s with headers %v: %d rows, want %d", path, len(tc.headers), len(rows), tc.want)
			}
		}
	}
	var tokens []map[string]any
	admin.json("GET", "/v1/tokens", nil, nil, &tokens)
	if len(tokens) != 1 || tokens[0]["budget_name"] != "Shop" {
		t.Fatalf("tokens: %+v", tokens)
	}
}
