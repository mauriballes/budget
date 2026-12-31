package ynab_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"app/internal/auth"
	"app/internal/ledger"
	"app/internal/ynab"
	"app/tests"
)

var march = time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)

func setup(t *testing.T) context.Context {
	t.Helper()
	return tests.New(t).Context()
}

func emptyBudget(t *testing.T, ctx context.Context, email string) int64 {
	t.Helper()
	u, err := auth.Register(ctx, email, "password1", "a@example.com")
	if err != nil {
		t.Fatal(err)
	}
	budget, err := ledger.FirstBudget(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return budget.ID
}

func fetch(t *testing.T, change func(*ynab.Plan)) *ynab.Plan {
	t.Helper()
	raw, err := os.ReadFile("testdata/plan.json")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" || r.URL.Path != "/plans/p1" {
			w.WriteHeader(401)
			w.Write([]byte(`{"error":{"id":"401","name":"not_authorized","detail":"bad"}}`))
			return
		}
		w.Write(raw)
	}))
	t.Cleanup(ts.Close)
	c := ynab.NewClient("tok")
	c.BaseURL = ts.URL
	p, err := c.GetPlan("p1")
	if err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(p)
	}
	return p
}

func TestImportMatchesYNAB(t *testing.T) {
	ctx := setup(t)
	budgetID := emptyBudget(t, ctx, "me@example.com")
	rep, err := ynab.Import(ctx, budgetID, []*ynab.Plan{fetch(t, nil)}, march, false)
	if err != nil || !rep.Committed || len(rep.Differences) != 0 {
		t.Fatalf("import: %v %+v", err, rep)
	}
	c := rep.Counts["BOB"]
	want := map[string]int{"accounts": 2, "categories": 3, "categorized": 6, "to Ready to Assign": 2, "transfers": 1,
		"assignments": 4, "overspend catch-ups": 1, "skipped off-budget accounts": 1, "skipped off-budget transactions": 1}
	for k, v := range want {
		if c[k] != v {
			t.Errorf("count %q = %d, want %d (all: %v)", k, c[k], v, c)
		}
	}

	accts, _ := ledger.ListAccounts(ctx, budgetID)
	if len(accts) != 2 || accts[0].Name != "Bank" || accts[0].Balance != 225000/10 || accts[0].Closed ||
		accts[1].Name != "Wallet" || !accts[1].Closed || accts[1].Balance != 0 {
		t.Fatalf("accounts: %+v", accts)
	}
	plan, _ := ledger.MonthPlan(ctx, budgetID, "2026-03")
	got := map[string]ledger.Category{}
	for _, g := range plan.Groups {
		for _, cat := range g.Categories {
			got[cat.Name] = cat
		}
	}
	if got["Food"].Hidden || !got["Rent"].Hidden || !got["Old"].Hidden {
		t.Fatalf("hidden flags (Rent hidden, Old in hidden group): %+v", got)
	}
	if got["Food"].Assigned != 28000 || got["Food"].Available != 0 || got["Rent"].Available != -3000 {
		t.Fatalf("March: %+v", got)
	}
	if plan.ReadyToAssign[0].Currency != "BOB" || plan.ReadyToAssign[0].Amount != 25500 {
		t.Fatalf("Ready to Assign: %+v", plan.ReadyToAssign)
	}
	txns, _ := ledger.ListTransactions(ctx, budgetID, accts[0].ID)
	var transfers, coop int
	for _, x := range txns {
		if x.Kind == "transfer" {
			transfers++
		}
		if x.Memo == "to coop" && x.CategoryID != nil && *x.CategoryID == got["Old"].ID && x.Amount == -1000 {
			coop++
		}
	}
	if transfers != 1 || coop != 1 {
		t.Fatalf("bank register: %d transfers, %d coop rows: %+v", transfers, coop, txns)
	}

	if _, err := ynab.Import(ctx, budgetID, []*ynab.Plan{fetch(t, nil)}, march, false); err == nil {
		t.Fatal("second import into a non-empty budget succeeded")
	}
	if again, _ := ledger.ListAccounts(ctx, budgetID); len(again) != 2 {
		t.Fatalf("refused import wrote accounts: %+v", again)
	}
}

func TestImportWritesNothingUnlessItAllMatches(t *testing.T) {
	cases := []struct {
		name   string
		change func(*ynab.Plan)
		dry    bool
		err    error
	}{
		{"dry run", nil, true, nil},
		{"one YNAB balance off by a cent", func(p *ynab.Plan) { p.Months[0].Categories[0].Balance += 10 }, false, ynab.ErrMismatch},
		{"split transaction", func(p *ynab.Plan) { p.Subtransactions = []ynab.Subtransaction{{ID: "s1"}} }, false, nil},
		{"credit card account", func(p *ynab.Plan) { p.Accounts[0].Type = "creditCard" }, false, nil},
		{"fraction of a cent", func(p *ynab.Plan) { p.Transactions[1].Amount = -300005 }, false, nil},
		{"fraction of a cent in an account balance", func(p *ynab.Plan) { p.Accounts[1].Balance = 1 }, false, nil},
		{"fraction of a cent in a category balance", func(p *ynab.Plan) { p.Months[2].Categories[2].Balance = 1 }, false, nil},
		{"fraction of a cent in Ready to Assign", func(p *ynab.Plan) { p.Months[2].ToBeBudgeted += 1 }, false, nil},
		{"no months", func(p *ynab.Plan) { p.Months = nil }, false, nil},
		{"current month missing", func(p *ynab.Plan) { p.Months = p.Months[:2] }, false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := setup(t)
			budgetID := emptyBudget(t, ctx, "me@example.com")
			rep, err := ynab.Import(ctx, budgetID, []*ynab.Plan{fetch(t, tc.change)}, march, tc.dry)
			if tc.dry {
				if err != nil || rep.Committed {
					t.Fatalf("dry run: %v %+v", err, rep)
				}
			} else if err == nil || (tc.err != nil && !errors.Is(err, tc.err)) {
				t.Fatalf("want error %v, got %v", tc.err, err)
			}
			if has, _ := ledger.HasData(ctx, budgetID); has {
				t.Fatal("something was written")
			}
		})
	}
}

func TestClientReportsYNABErrors(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{"error":{"id":"429","name":"too_many_requests","detail":"Too many requests"}}`))
	}))
	defer ts.Close()
	c := ynab.NewClient("tok")
	c.BaseURL = ts.URL
	if _, err := c.ListPlans(); err == nil || !strings.Contains(err.Error(), "too_many_requests") {
		t.Fatalf("want YNAB's error, got %v", err)
	}
}

func TestTransferKeepsEachSidesMemo(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		ctx := setup(t)
		budgetID := emptyBudget(t, ctx, "me@example.com")
		p := fetch(t, func(p *ynab.Plan) {
			out, in := "sent to wallet", "cash from bank"
			p.Transactions[3].Memo, p.Transactions[4].Memo = &out, &in
			if reversed {
				p.Transactions[3], p.Transactions[4] = p.Transactions[4], p.Transactions[3]
			}
		})
		if _, err := ynab.Import(ctx, budgetID, []*ynab.Plan{p}, march, false); err != nil {
			t.Fatal(err)
		}
		accts, _ := ledger.ListAccounts(ctx, budgetID)
		memoOf := func(acct int64) string {
			txns, _ := ledger.ListTransactions(ctx, budgetID, acct)
			for _, x := range txns {
				if x.Kind == "transfer" {
					return x.Memo
				}
			}
			return ""
		}
		if b, w := memoOf(accts[0].ID), memoOf(accts[1].ID); b != "sent to wallet" || w != "cash from bank" {
			t.Fatalf("reversed=%v: bank %q, wallet %q", reversed, b, w)
		}
	}
}
