package feature_test

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/internal/auth"
	"app/internal/jev"
	"app/internal/ledger"
	"app/models"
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

func TestOnlyTheOwnerDeletesRestoresAndLosesABudgetAfterThirtyDays(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob, carol, eve := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com"), member(t, ctx, "carol@example.com"), member(t, ctx, "eve@example.com")
	home, bobs := budgetOf(t, ctx, alice), budgetOf(t, ctx, bob)
	created, err := ledger.CreateBudget(ctx, alice.ID, "Shop")
	if err != nil {
		t.Fatal(err)
	}
	shop := created.ID
	fill := func(budget int64) string {
		t.Helper()
		wallet, _ := ledger.CreateAccount(ctx, budget, "Wallet", "cash", "BOB", 5000, "2026-11-01")
		bank, _ := ledger.CreateAccount(ctx, budget, "Bank", "checking", "BOB", 0, "2026-11-01")
		group, _ := ledger.CreateGroup(ctx, budget, "Everyday")
		food, _ := ledger.CreateCategory(ctx, budget, group.ID, "Food", "BOB")
		if err := ledger.Assign(ctx, budget, food.ID, "2026-11", 900); err != nil {
			t.Fatal(err)
		}
		if err := ledger.Transfer(ctx, budget, wallet.ID, bank.ID, 300, "2026-11-02", ""); err != nil {
			t.Fatal(err)
		}
		if _, err := ledger.AddTransaction(ctx, budget, ledger.Transaction{AccountID: wallet.ID, CategoryID: &food.ID, Amount: -100, Date: "2026-11-02"}); err != nil {
			t.Fatal(err)
		}
		amount, currency := int64(100), "BOB"
		if _, err := ledger.InsertDraft(ctx, budget, "pan 1 bs", &amount, &currency, &wallet.ID, &food.ID, nil); err != nil {
			t.Fatal(err)
		}
		token, _, err := auth.CreateToken(ctx, alice.ID, budget, "agent", auth.PermissionFull)
		if err != nil {
			t.Fatal(err)
		}
		if err := ledger.CreateYearPlan(ctx, budget, "BOB", 1000, 0); err != nil {
			t.Fatal(err)
		}
		year, err := ledger.GetYearPlan(ctx, budget, "BOB")
		if err != nil {
			t.Fatal(err)
		}
		if err := ledger.UpdateYearPlanIncome(ctx, budget, year.ID, 1000, map[string]*int64{year.StartMonth: &amount}); err != nil {
			t.Fatal(err)
		}
		if err := ledger.AddYearItem(ctx, budget, year.ID, ledger.YearItemEdit{CategoryID: &food.ID, Kind: ledger.YearItemMonthly, Amount: 100}); err != nil {
			t.Fatal(err)
		}
		return token
	}
	homeToken, shopToken := fill(home), fill(shop)
	for _, budget := range []int64{home, shop} {
		share(t, ctx, alice, bob, budget, ledger.AccessEdit)
		share(t, ctx, alice, carol, budget, ledger.AccessView)
		if _, err := ledger.Invite(ctx, alice.ID, budget, eve.Email, ledger.AccessView, false); err != nil {
			t.Fatal(err)
		}
	}
	tables := []string{"accounts", "category_groups", "categories", "transactions", "assignments", "drafts", "agent_tokens", "budget_members", "budget_invitations",
		"year_plans", "year_plan_incomes", "year_plan_items"}
	rows := func(budget int64) map[string]int {
		t.Helper()
		counts := map[string]int{}
		for _, table := range tables {
			var n int
			if err := db.From(ctx).QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table+` WHERE budget_id = ?`, budget).Scan(&n); err != nil {
				t.Fatal(err)
			}
			counts[table] = n
		}
		return counts
	}
	homeBefore, shopBefore := rows(home), rows(shop)
	for table, n := range shopBefore {
		if n == 0 {
			t.Fatalf("the test left %s empty", table)
		}
	}

	path := fmt.Sprintf("/budgets/%d", shop)
	shopName := map[string]any{"name": "Shop"}
	for _, user := range []*models.User{bob, carol, eve} {
		client.ActingAs(user).WithSession(map[string]any{"budget_id": shop}).DeleteJSON(path, shopName).AssertInvalidMessage("name", "not found")
	}
	as := client.ActingAs(alice).WithSession(map[string]any{"budget_id": shop})
	for _, name := range []string{"", "shop", "My budget"} {
		as.DeleteJSON(path, map[string]any{"name": name}).AssertInvalidMessage("name", "type the budget's name exactly to delete it")
	}
	if after := rows(shop); !maps.Equal(after, shopBefore) {
		t.Fatalf("a refused delete removed rows: %v, had %v", after, shopBefore)
	}

	invitation, err := ledger.Invite(ctx, alice.ID, shop, eve.Email, ledger.AccessView, false)
	if err != nil {
		t.Fatal(err)
	}

	as.DeleteJSON(path, shopName).AssertRedirect("/")
	if after := rows(shop); !maps.Equal(after, shopBefore) {
		t.Fatalf("the trash lost rows: %v, had %v", after, shopBefore)
	}
	as.Get("/").AssertProp("budget.id", home)
	editor := client.ActingAs(bob).WithSession(map[string]any{"budget_id": shop})
	editor.Get("/").AssertProp("budget.id", bobs)
	client.WithToken(shopToken).Get("/v1/plan").AssertStatus(401)
	client.WithToken(shopToken).PostJSON("/v1/notes", map[string]any{"text": "pan 1 bs"}).AssertStatus(401)
	client.WithToken(homeToken).Get("/v1/plan").AssertOK()
	if _, err := ledger.AcceptInvitation(ctx, eve.ID, invitation); !errors.Is(err, ledger.ErrInvitationInvalid) {
		t.Fatalf("an invitation opened a deleted budget: %v", err)
	}
	as.DeleteJSON(path, shopName).AssertInvalidMessage("name", "not found")
	as.From("/settings").Patch(path, url.Values{"name": {"Renamed"}}).AssertInvalidMessage("name", "not found")
	as.From("/settings").Put("/current-budget", url.Values{"budget_id": {itoa(shop)}}).AssertInvalidMessage("budget_id", "not found")
	if tokens, _ := auth.ListTokens(ctx, alice.ID); len(tokens) != 1 {
		t.Fatalf("tokens of a deleted budget are listed: %+v", tokens)
	}

	for _, user := range []*models.User{bob, carol, eve} {
		other := client.ActingAs(user)
		other.Get("/settings").AssertProp("deletedBudgets", []any{})
		other.From("/settings").Post(path+"/restore", nil).AssertInvalidMessage("budget", "not found")
	}
	deletedAt := func(when time.Time) {
		t.Helper()
		if _, err := db.From(ctx).ExecContext(ctx, `UPDATE budgets SET deleted_at = ? WHERE id = ?`, when.UTC().Format(time.RFC3339), shop); err != nil {
			t.Fatal(err)
		}
	}
	erase := func() {
		t.Helper()
		if err := client.Tick("erase-expired-budgets"); err != nil {
			t.Fatal(err)
		}
	}
	const thirtyDays = 30 * 24 * time.Hour
	deletedAt(time.Now().Add(-thirtyDays + time.Minute))
	erase()
	as.Get("/settings").AssertProp("deletedBudgets.0.id", shop).AssertProp("deletedBudgets.0.name", "Shop")
	as.From("/settings").Post(path+"/restore", nil).AssertRedirect("/")
	as.Get("/settings").AssertProp("budget.id", shop).AssertProp("deletedBudgets", []any{})
	editor.Get("/").AssertProp("budget.id", shop).AssertProp("budget.access", "edit")
	client.WithToken(shopToken).Get("/v1/plan").AssertOK()
	if after := rows(shop); !maps.Equal(after, shopBefore) {
		t.Fatalf("restoring changed rows: %v, had %v", after, shopBefore)
	}
	as.From("/settings").Post(path+"/restore", nil).AssertInvalidMessage("budget", "not found")

	as.DeleteJSON(path, shopName).AssertRedirect("/")
	deletedAt(time.Now().Add(-thirtyDays - time.Minute))
	as.Get("/settings").AssertProp("deletedBudgets", []any{})
	as.From("/settings").Post(path+"/restore", nil).AssertInvalidMessage("budget", "not found")
	erase()
	for table, n := range rows(shop) {
		if n != 0 {
			t.Errorf("%d rows of %s outlived their budget", n, table)
		}
	}
	client.AssertDatabaseMissing("budgets", db.Values{"id": shop})
	client.AssertDatabaseHas("budgets", db.Values{"id": home})
	if after := rows(home); !maps.Equal(after, homeBefore) {
		t.Errorf("erasing one budget changed another: %v, had %v", after, homeBefore)
	}
}

func TestADeletedBudgetShowsItsLastDayInLaPaz(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	home := budgetOf(t, ctx, alice)
	deleted := time.Now().UTC().AddDate(0, 0, -2).Truncate(24 * time.Hour).Add(2 * time.Hour)
	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE budgets SET deleted_at = ? WHERE id = ?`, deleted.Format(time.RFC3339), home); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(alice).Get("/settings").AssertProp("deletedBudgets.0.restorable_until", deleted.AddDate(0, 0, 29).Format("2006-01-02"))
}

func TestAnErasedBudgetsPageCannotWriteToTheNextOne(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	budgetOf(t, ctx, alice)
	as := client.ActingAs(alice)
	newest := func(name string) int64 {
		t.Helper()
		as.Post("/budgets", url.Values{"name": {name}}).AssertRedirect("/")
		budgets, err := ledger.ListBudgets(ctx, alice.ID)
		if err != nil || len(budgets) != 2 {
			t.Fatalf("budgets: %v %+v", err, budgets)
		}
		return budgets[1].ID
	}
	erased := newest("Shop")
	as.DeleteJSON(fmt.Sprintf("/budgets/%d", erased), map[string]any{"name": "Shop"}).AssertRedirect("/")
	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE budgets SET deleted_at = '2026-01-01T00:00:00Z' WHERE id = ?`, erased); err != nil {
		t.Fatal(err)
	}
	if err := client.Tick("erase-expired-budgets"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("budgets", db.Values{"id": erased})
	next := newest("Next")

	as.WithHeader("X-Inertia", "true").WithHeader("X-Budget", itoa(erased)).Post("/category-groups", url.Values{"name": {"Everyday"}}).AssertStatus(409)
	if has, _ := ledger.HasData(ctx, next); has {
		t.Fatal("the erased budget's page wrote to the next budget")
	}
}
