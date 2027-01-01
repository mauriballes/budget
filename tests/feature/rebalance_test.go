package feature_test

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/internal/ledger"
	"app/models"
	"app/tests"
)

type rebalanceBudget struct {
	id                      int64
	wallet                  int64
	food, fun, trip, abroad int64
}

func newRebalanceBudget(t *testing.T, ctx context.Context, user *models.User) rebalanceBudget {
	t.Helper()
	b := rebalanceBudget{id: budgetOf(t, ctx, user)}
	wallet, err := ledger.CreateAccount(ctx, b.id, "Wallet", "cash", "BOB", 100000, "2026-11-01")
	if err != nil {
		t.Fatal(err)
	}
	b.wallet = wallet.ID
	group, _ := ledger.CreateGroup(ctx, b.id, "Everyday")
	for _, c := range []struct {
		id             *int64
		name, currency string
	}{{&b.food, "Food", "BOB"}, {&b.fun, "Fun", "BOB"}, {&b.trip, "Trip", "BOB"}, {&b.abroad, "Abroad", "USD"}} {
		category, err := ledger.CreateCategory(ctx, b.id, group.ID, c.name, c.currency)
		if err != nil {
			t.Fatal(err)
		}
		*c.id = category.ID
	}
	if err := ledger.Assign(ctx, b.id, b.trip, "2026-11", 30000); err != nil {
		t.Fatal(err)
	}
	b.spend(t, ctx, b.food, 5000)
	b.spend(t, ctx, b.fun, 2000)
	return b
}

func (b rebalanceBudget) spend(t *testing.T, ctx context.Context, category, amount int64) *ledger.Transaction {
	t.Helper()
	spent, err := ledger.AddTransaction(ctx, b.id, ledger.Transaction{AccountID: b.wallet, CategoryID: &category, Amount: -amount, Date: "2026-11-02"})
	if err != nil {
		t.Fatal(err)
	}
	return spent
}

func (b rebalanceBudget) draft(t *testing.T, ctx context.Context, moves ...map[string]any) map[string]any {
	t.Helper()
	plan, err := ledger.MonthPlan(ctx, b.id, "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := ledger.PlanFingerprint(plan, "BOB")
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"month": "2026-11", "currency": "BOB", "fingerprint": fingerprint, "moves": moves}
}

func (b rebalanceBudget) assertBalances(t *testing.T, ctx context.Context, readyToAssign, food, fun, trip int64) {
	t.Helper()
	got := []int64{}
	rta, err := ledger.ReadyToAssign(ctx, b.id, "BOB")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, rta)
	for _, id := range []int64{b.food, b.fun, b.trip} {
		available, err := ledger.CategoryAvailable(ctx, b.id, id, "2026-11")
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, available)
	}
	want := []int64{readyToAssign, food, fun, trip}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Ready to Assign, Food, Fun, Trip = %v, want %v", got, want)
		}
	}
}

func move(from, to, amount int64) map[string]any {
	return map[string]any{"from": from, "to": to, "amount": amount}
}

func TestRebalanceAppliesEveryMoveOrNone(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	alice.LabsRebalance = true
	b := newRebalanceBudget(t, ctx, alice)
	as := client.ActingAs(alice).From("/rebalance?month=2026-11")
	b.assertBalances(t, ctx, 70000, -5000, -2000, 30000)

	for _, c := range []struct {
		bad     map[string]any
		message string
	}{
		{move(0, b.abroad, 100), "not found"},
		{move(0, 999999, 100), "not found"},
		{move(0, b.fun, 0), "amount must be more than zero"},
		{move(0, b.fun, -100), "amount must be more than zero"},
		{move(b.fun, b.fun, 100), "a move needs two different places"},
		{move(0, 0, 100), "a move needs two different places"},
	} {
		as.PostJSON("/rebalance", b.draft(t, ctx, move(0, b.food, 5000), c.bad)).AssertInvalidMessage("moves", c.message)
		b.assertBalances(t, ctx, 70000, -5000, -2000, 30000)
	}
	as.PostJSON("/rebalance", b.draft(t, ctx)).AssertInvalidMessage("moves", "there are no moves to apply")

	as.PostJSON("/rebalance", b.draft(t, ctx, move(0, b.food, 4000), move(b.trip, b.food, 1000), move(b.trip, b.fun, 2000), move(b.trip, 0, 500))).AssertValid()
	b.assertBalances(t, ctx, 66500, 0, 0, 26500)
}

func TestRebalanceRefusesMovesPlannedOnOldBalances(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	alice.LabsRebalance = true
	b := newRebalanceBudget(t, ctx, alice)
	as := client.ActingAs(alice).From("/rebalance?month=2026-11")
	const changed = "nothing was saved: your balances changed while this page was open. Review your moves and apply them again."

	planned := b.draft(t, ctx, move(0, b.food, 5000))
	spent := b.spend(t, ctx, b.fun, 100)
	as.PostJSON("/rebalance", planned).AssertInvalidMessage("moves", changed)
	b.assertBalances(t, ctx, 70000, -5000, -2100, 30000)

	planned = b.draft(t, ctx, move(0, b.food, 5000))
	edited := *spent
	edited.Amount = -300
	if _, err := ledger.UpdateTransaction(ctx, b.id, edited); err != nil {
		t.Fatal(err)
	}
	as.PostJSON("/rebalance", planned).AssertInvalidMessage("moves", changed)

	planned = b.draft(t, ctx, move(0, b.food, 5000))
	category, _ := ledger.GetCategory(ctx, b.id, b.trip)
	if _, err := ledger.UpdateCategory(ctx, b.id, b.trip, ledger.CategoryEdit{Name: category.Name, GroupID: category.GroupID, Target: 40000}); err != nil {
		t.Fatal(err)
	}
	as.PostJSON("/rebalance", planned).AssertInvalidMessage("moves", changed)
	b.assertBalances(t, ctx, 70000, -5000, -2300, 30000)

	planned = b.draft(t, ctx, move(0, b.food, 5000))
	as.PostJSON("/rebalance", planned).AssertValid()
	as.PostJSON("/rebalance", planned).AssertInvalidMessage("moves", changed)
	b.assertBalances(t, ctx, 65000, 0, -2300, 30000)
}

func TestRebalanceCannotTouchAnotherBudget(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	bob.LabsRebalance = true
	hers, his := newRebalanceBudget(t, ctx, alice), newRebalanceBudget(t, ctx, bob)
	as := client.ActingAs(bob).From("/rebalance?month=2026-11")
	as.PostJSON("/rebalance", his.draft(t, ctx, move(hers.trip, his.food, 5000))).AssertInvalidMessage("moves", "not found")
	as.PostJSON("/rebalance", his.draft(t, ctx, move(0, hers.food, 5000))).AssertInvalidMessage("moves", "not found")
	hers.assertBalances(t, ctx, 70000, -5000, -2000, 30000)
	his.assertBalances(t, ctx, 70000, -5000, -2000, 30000)
}

func TestEachLabsSwitchLeavesTheOtherAlone(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	current := func() *models.User {
		t.Helper()
		user, err := db.SelectOne[models.User](ctx, `SELECT * FROM users WHERE id = ?`, alice.ID)
		if err != nil {
			t.Fatal(err)
		}
		return &user
	}
	flip := func(lab, on string, yearPlan, rebalance bool) {
		t.Helper()
		client.ActingAs(current()).From("/settings").Put("/settings/labs", url.Values{lab: {on}}).AssertRedirect("/settings")
		user := current()
		if user.LabsYearPlan != yearPlan || user.LabsRebalance != rebalance {
			got, _ := json.Marshal([]bool{user.LabsYearPlan, user.LabsRebalance})
			t.Fatalf("after %s=%s year plan and rebalance are %s", lab, on, got)
		}
	}

	client.ActingAs(current()).Get("/rebalance").AssertStatus(404)
	client.ActingAs(current()).PostJSON("/rebalance", map[string]any{}).AssertStatus(404)
	flip("year_plan", "true", true, false)
	flip("rebalance", "true", true, true)
	client.ActingAs(current()).Get("/rebalance").AssertOK().AssertInertia("Rebalance").AssertProp("auth.user.labs.rebalance", true)
	flip("year_plan", "false", false, true)
	flip("rebalance", "false", false, false)
}
