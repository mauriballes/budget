package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/internal/ledger"
	"app/models"
	"app/tests"
)

func yearPlan(t *testing.T, ctx context.Context, budget int64, currency string) *ledger.YearPlan {
	t.Helper()
	plan, err := ledger.GetYearPlan(ctx, budget, currency)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func newYearPlan(t *testing.T, ctx context.Context, budget, income, starting int64, start string) *ledger.YearPlan {
	t.Helper()
	if err := ledger.CreateYearPlan(ctx, budget, "USD", income, starting); err != nil {
		t.Fatal(err)
	}
	plan := yearPlan(t, ctx, budget, "USD")
	if err := ledger.UpdateYearPlanStart(ctx, budget, plan.ID, start, starting); err != nil {
		t.Fatal(err)
	}
	return yearPlan(t, ctx, budget, "USD")
}

func addYearItem(t *testing.T, ctx context.Context, budget, plan int64, item ledger.YearItemEdit) {
	t.Helper()
	if err := ledger.AddYearItem(ctx, budget, plan, item); err != nil {
		t.Fatal(err)
	}
}

func runningTotals(plan *ledger.YearPlan) []int64 {
	var out []int64
	for _, m := range plan.Months {
		out = append(out, m.RunningTotal)
	}
	return out
}

func itemMonths(t *testing.T, items []ledger.YearItem, name string) map[string]int64 {
	t.Helper()
	for _, item := range items {
		if item.Name != name {
			continue
		}
		out := map[string]int64{}
		for n, amount := range item.Months {
			if amount != nil {
				out[fmt.Sprint(n)] = *amount
			}
		}
		return out
	}
	t.Fatalf("no item %s in %+v", name, items)
	return nil
}

func assertMonths(t *testing.T, got map[string]int64, want ...int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("months = %v, want %v from the first one", got, want)
	}
	for n, amount := range want {
		if got[fmt.Sprint(n)] != amount {
			t.Fatalf("months = %v, want %v from the first one", got, want)
		}
	}
}

func TestAYearPlanCarriesWhatIsLeftIntoLaterMonths(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budget := budgetOf(t, ctx, member(t, ctx, "alice@example.com"))
	plan := newYearPlan(t, ctx, budget, 1000, 50, "2027-11")
	addYearItem(t, ctx, budget, plan.ID, ledger.YearItemEdit{Name: "Living", Kind: "monthly", Amount: 900})
	addYearItem(t, ctx, budget, plan.ID, ledger.YearItemEdit{Name: "Trip", Kind: "monthly", Amount: 300, StartMonth: "2027-12", EndMonth: "2028-01"})
	zero, bonus := int64(0), int64(2500)
	if err := ledger.UpdateYearPlanIncome(ctx, budget, plan.ID, 1000, map[string]*int64{"2028-03": &zero, "2028-04": &bonus}); err != nil {
		t.Fatal(err)
	}

	got := yearPlan(t, ctx, budget, "USD")
	if got.Months[0].Month != "2027-11" || got.Months[2].Month != "2028-01" || got.Months[11].Month != "2028-10" {
		t.Fatalf("months = %+v", got.Months)
	}
	want := []int64{150, -50, -250, -150, -1050, 550, 650, 750, 850, 950, 1050, 1150}
	if totals := runningTotals(got); !slices.Equal(totals, want) {
		t.Fatalf("running totals = %v, want %v", totals, want)
	}
	if left := got.Months[1].Left; left != -200 {
		t.Fatalf("left in December = %d, want -200", left)
	}

	if err := ledger.UpdateYearPlanIncome(ctx, budget, plan.ID, 1000, map[string]*int64{"2028-03": nil}); err != nil {
		t.Fatal(err)
	}
	got = yearPlan(t, ctx, budget, "USD")
	if got.Months[4].Income != 1000 || got.Months[4].OwnIncome != nil || got.Months[5].Income != 2500 {
		t.Fatalf("clearing March also changed another month, or kept its amount: %+v", got.Months[4:6])
	}
}

func TestAYearPlanSplitsTotalsToTheCent(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budget := budgetOf(t, ctx, member(t, ctx, "alice@example.com"))
	plan := newYearPlan(t, ctx, budget, 0, 0, "2027-02")
	addYearItem(t, ctx, budget, plan.ID, ledger.YearItemEdit{Name: "Trip", Kind: "total", Amount: 200000, StartMonth: "2027-02", EndMonth: "2027-04"})
	addYearItem(t, ctx, budget, plan.ID, ledger.YearItemEdit{Name: "Car", Kind: "total", Amount: 1001, StartMonth: "2026-12", EndMonth: "2027-03"})
	addYearItem(t, ctx, budget, plan.ID, ledger.YearItemEdit{Name: "Later", Kind: "total", Amount: 500, StartMonth: "2028-02", EndMonth: "2028-03"})
	addYearItem(t, ctx, budget, plan.ID, ledger.YearItemEdit{Name: "Living", Kind: "monthly", Amount: 10})

	got := yearPlan(t, ctx, budget, "USD")
	assertMonths(t, itemMonths(t, got.Items, "Trip"), 66667, 66667, 66666)
	assertMonths(t, itemMonths(t, got.Items, "Car"), 250, 250)
	if len(got.Outside) != 1 || got.Outside[0].Name != "Later" {
		t.Fatalf("outside = %+v", got.Outside)
	}
	if got.Items[0].Name != "Living" {
		t.Fatalf("an item without a first month is not on top: %+v", got.Items)
	}

	for _, start := range []string{"2026-12", "2027-03"} {
		if err := ledger.UpdateYearPlanStart(ctx, budget, plan.ID, start, 0); err != nil {
			t.Fatal(err)
		}
		if living := itemMonths(t, yearPlan(t, ctx, budget, "USD").Items, "Living"); len(living) != 12 {
			t.Fatalf("starting in %s, living costs fill %d months", start, len(living))
		}
	}
	assertMonths(t, itemMonths(t, yearPlan(t, ctx, budget, "USD").Items, "Trip"), 66667, 66666)
}

func TestANewYearPlanCopiesTargetsAndWhatGoalsStillNeed(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budget := budgetOf(t, ctx, member(t, ctx, "alice@example.com"))
	today := time.Now().In(laPazTZ())
	firstOfMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	month := func(n int) string { return firstOfMonth.AddDate(0, n, 0).Format("2006-01") }
	group, _ := ledger.CreateGroup(ctx, budget, "Everyday")
	category := func(name, currency string, edit ledger.CategoryEdit) int64 {
		t.Helper()
		c, err := ledger.CreateCategory(ctx, budget, group.ID, name, currency)
		if err != nil {
			t.Fatal(err)
		}
		edit.Name, edit.GroupID = name, group.ID
		if _, err := ledger.UpdateCategory(ctx, budget, c.ID, edit); err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	assign := func(id, amount int64) {
		t.Helper()
		if err := ledger.Assign(ctx, budget, id, month(0), amount); err != nil {
			t.Fatal(err)
		}
	}
	category("Rent", "USD", ledger.CategoryEdit{Target: 700})
	assign(category("Trip", "USD", ledger.CategoryEdit{Goal: 1000, GoalDate: month(3) + "-15"}), 400)
	category("Someday", "USD", ledger.CategoryEdit{Goal: 1200})
	category("Now", "USD", ledger.CategoryEdit{Goal: 90, GoalDate: today.Format("2006-01-02")})
	assign(category("Met", "USD", ledger.CategoryEdit{Goal: 50}), 50)
	category("Plain", "USD", ledger.CategoryEdit{})
	category("Bolivianos", "BOB", ledger.CategoryEdit{Target: 300})
	if err := ledger.SetCategoryHidden(ctx, budget, category("Hidden", "USD", ledger.CategoryEdit{Target: 10}), true); err != nil {
		t.Fatal(err)
	}

	if err := ledger.CreateYearPlan(ctx, budget, "USD", 5000, 0); err != nil {
		t.Fatal(err)
	}
	plan := yearPlan(t, ctx, budget, "USD")
	if plan.StartMonth != month(1) {
		t.Fatalf("starts %s, want %s", plan.StartMonth, month(1))
	}
	if len(plan.Items) != 4 {
		t.Fatalf("copied %+v", plan.Items)
	}
	assertMonths(t, itemMonths(t, plan.Items, "Rent"), 700, 700, 700, 700, 700, 700, 700, 700, 700, 700, 700, 700)
	assertMonths(t, itemMonths(t, plan.Items, "Trip"), 200, 200, 200)
	assertMonths(t, itemMonths(t, plan.Items, "Someday"), 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100)
	assertMonths(t, itemMonths(t, plan.Items, "Now"), 90)
	if err := ledger.CreateYearPlan(ctx, budget, "USD", 0, 0); err == nil {
		t.Fatal("a second plan replaced or joined the first")
	}
}

func TestAYearPlanNeverChangesTheBudget(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice := member(t, ctx, "alice@example.com")
	alice.LabsYearPlan = true
	budget := budgetOf(t, ctx, alice)
	if _, err := ledger.CreateAccount(ctx, budget, "Bank", "checking", "USD", 5000, "2026-11-01"); err != nil {
		t.Fatal(err)
	}
	group, _ := ledger.CreateGroup(ctx, budget, "Everyday")
	rent, _ := ledger.CreateCategory(ctx, budget, group.ID, "Rent", "USD")
	if _, err := ledger.UpdateCategory(ctx, budget, rent.ID, ledger.CategoryEdit{Name: "Rent", GroupID: group.ID, Target: 700}); err != nil {
		t.Fatal(err)
	}
	snapshot := func() string {
		t.Helper()
		month, err := ledger.MonthPlan(ctx, budget, "2026-11")
		if err != nil {
			t.Fatal(err)
		}
		accounts, _ := ledger.ListAccounts(ctx, budget)
		out, _ := json.Marshal([]any{month, accounts})
		return string(out)
	}
	before := snapshot()

	as := client.ActingAs(alice).From("/year-plan?currency=USD")
	as.Get("/year-plan?currency=USD").AssertOK().AssertInertia("YearPlan").AssertProp("plan", nil).AssertProp("categories.0.name", "Rent")
	as.PostJSON("/year-plans", map[string]any{"currency": "USD", "monthly_income": 1000, "starting_money": 20}).AssertValid()
	as.Get("/year-plan").AssertProp("currency", "USD").AssertProp("plan.months.0.running_total", 320)
	plan := yearPlan(t, ctx, budget, "USD")
	path := fmt.Sprintf("/year-plans/%d", plan.ID)
	as.PutJSON(path+"/income", map[string]any{"monthly_income": 900, "months": map[string]any{plan.Months[1].Month: 100}}).AssertValid()
	as.PostJSON(path+"/items", map[string]any{"name": "Laptop", "kind": "total", "amount": 400, "start_month": plan.Months[0].Month, "end_month": plan.Months[1].Month}).AssertValid()
	got := as.Get("/year-plan?currency=USD")
	got.AssertProp("plan.months.0.running_total", 20).AssertProp("plan.months.1.running_total", -780)
	item := fmt.Sprintf("/year-plan-items/%d", yearPlan(t, ctx, budget, "USD").Items[1].ID)
	as.PatchJSON(item, map[string]any{"category_id": rent.ID, "name": "ignored", "kind": "monthly", "amount": 5}).AssertValid()
	as.Get("/year-plan?currency=USD").AssertProp("plan.items.1.name", "Rent")
	as.Delete(item).AssertValid()
	as.PatchJSON(path, map[string]any{"start_month": "2026-11", "starting_money": 0}).AssertValid()
	if after := snapshot(); after != before {
		t.Fatalf("editing the year plan changed the budget:\n%s\n%s", before, after)
	}
	as.Delete(path).AssertRedirect("/year-plan?currency=USD")
	as.Get("/year-plan?currency=USD").AssertProp("plan", nil)
	if after := snapshot(); after != before {
		t.Fatalf("deleting the year plan changed the budget:\n%s\n%s", before, after)
	}
}

func TestYearPlanItemsAreChecked(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	alice.LabsYearPlan, bob.LabsYearPlan = true, true
	home, other := budgetOf(t, ctx, alice), budgetOf(t, ctx, bob)
	plan := newYearPlan(t, ctx, home, 1000, 0, "2027-02")
	addYearItem(t, ctx, home, plan.ID, ledger.YearItemEdit{Name: "Living", Kind: "monthly", Amount: 10})
	item := yearPlan(t, ctx, home, "USD").Items[0].ID
	group, _ := ledger.CreateGroup(ctx, home, "Everyday")
	food, _ := ledger.CreateCategory(ctx, home, group.ID, "Food", "BOB")
	bobsGroup, _ := ledger.CreateGroup(ctx, other, "Everyday")
	bobs, _ := ledger.CreateCategory(ctx, other, bobsGroup.ID, "Food", "USD")

	path, itemPath := fmt.Sprintf("/year-plans/%d", plan.ID), fmt.Sprintf("/year-plan-items/%d", item)
	as := client.ActingAs(alice).From("/year-plan")
	for _, c := range []struct {
		body    map[string]any
		message string
	}{
		{map[string]any{"category_id": food.ID, "kind": "monthly", "amount": 5}, "choose a category in USD"},
		{map[string]any{"category_id": bobs.ID, "kind": "monthly", "amount": 5}, "not found"},
		{map[string]any{"name": " ", "kind": "monthly", "amount": 5}, "name is required"},
		{map[string]any{"name": "X", "kind": "monthly", "amount": 0}, "amount must be more than zero"},
		{map[string]any{"name": "X", "kind": "weekly", "amount": 5}, "amount is either monthly or a total"},
		{map[string]any{"name": "X", "kind": "total", "amount": 5, "start_month": "2027-02"}, "a total needs a first and a last month"},
		{map[string]any{"name": "X", "kind": "monthly", "amount": 5, "start_month": "2027-2"}, "month must be YYYY-MM"},
		{map[string]any{"name": "X", "kind": "total", "amount": 5, "start_month": "2027-03", "end_month": "2027-02"}, "the last month is before the first one"},
	} {
		as.PostJSON(path+"/items", c.body).AssertInvalidMessage("item", c.message)
		as.PatchJSON(itemPath, c.body).AssertInvalidMessage("item", c.message)
	}
	as.PatchJSON(path, map[string]any{"start_month": "soon"}).AssertInvalidMessage("plan", "month must be YYYY-MM")
	as.PutJSON(path+"/income", map[string]any{"monthly_income": -1}).AssertInvalidMessage("income", "income and starting money can't be negative")

	valid := map[string]any{"name": "X", "kind": "monthly", "amount": 5, "start_month": "2027-02"}
	intruder := client.ActingAs(bob).From("/year-plan")
	intruder.Get("/year-plan?currency=USD").AssertProp("plan", nil)
	intruder.PostJSON(path+"/items", valid).AssertInvalidMessage("item", "not found")
	intruder.PatchJSON(itemPath, valid).AssertInvalidMessage("item", "not found")
	intruder.Delete(itemPath).AssertInvalidMessage("item", "not found")
	intruder.PatchJSON(path, valid).AssertInvalidMessage("plan", "not found")
	intruder.PutJSON(path+"/income", map[string]any{"monthly_income": 1, "months": map[string]any{"2027-02": 5}}).AssertInvalidMessage("income", "not found")
	intruder.Delete(path).AssertInvalidMessage("plan", "not found")
	after := yearPlan(t, ctx, home, "USD")
	if after.MonthlyIncome != 1000 || after.Months[0].OwnIncome != nil || len(after.Items) != 1 || after.Items[0].Amount != 10 {
		t.Fatalf("a refused write changed the plan: %+v", after)
	}
}

func TestTheLabsSwitchShowsAndHidesTheYearPlan(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	alice, bob := member(t, ctx, "alice@example.com"), member(t, ctx, "bob@example.com")
	home := budgetOf(t, ctx, alice)
	budgetOf(t, ctx, bob)
	plan := newYearPlan(t, ctx, home, 1000, 0, "2027-02")
	share(t, ctx, alice, bob, home, ledger.AccessView)
	asBob := func() *models.User {
		t.Helper()
		user, err := db.SelectOne[models.User](ctx, `SELECT * FROM users WHERE id = ?`, bob.ID)
		if err != nil {
			t.Fatal(err)
		}
		return &user
	}
	flip := func(on string) {
		t.Helper()
		client.ActingAs(asBob()).WithSession(map[string]any{"budget_id": home}).From("/settings").
			Put("/settings/labs", url.Values{"year_plan": {on}}).AssertRedirect("/settings")
	}

	off := client.ActingAs(asBob()).WithSession(map[string]any{"budget_id": home})
	off.Get("/settings").AssertProp("auth.user.labs.year_plan", false)
	off.Get("/year-plan").AssertStatus(404)
	off.Delete(fmt.Sprintf("/year-plans/%d", plan.ID)).AssertStatus(404)

	flip("true")
	on := client.ActingAs(asBob()).WithSession(map[string]any{"budget_id": home})
	on.Get("/year-plan").AssertOK().AssertProp("auth.user.labs.year_plan", true).AssertProp("plan.id", plan.ID)
	client.ActingAs(alice).Get("/year-plan").AssertStatus(404)

	flip("false")
	client.ActingAs(asBob()).Get("/year-plan").AssertStatus(404)
	flip("true")
	client.ActingAs(asBob()).WithSession(map[string]any{"budget_id": home}).Get("/year-plan").AssertProp("plan.id", plan.ID)
}
