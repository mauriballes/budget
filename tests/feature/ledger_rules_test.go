package feature_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"app/internal/jev"
	"app/internal/ledger"
)

func ledgerState(c *client) string {
	c.t.Helper()
	var accounts, drafts []map[string]any
	var plan map[string]any
	c.json("GET", "/v1/accounts", nil, nil, &accounts)
	c.json("GET", "/v1/drafts", nil, nil, &drafts)
	c.json("GET", "/v1/plan?month=2026-12", nil, nil, &plan)
	return fmt.Sprint(accounts, drafts, plan)
}

func TestEveryWriteRefusesClosedAccountsAndImpossibleDates(t *testing.T) {
	ts := setupClassifier(t, jev.Fake{})
	c := loginAdmin(t, ts)
	var bank, wallet, old, group, food, tok, spend, draft map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Bank", "type": "checking", "currency": "BOB", "starting_balance": 100000, "date": "2026-11-01"}, nil, &bank)
	c.json("POST", "/v1/accounts", map[string]any{"name": "Wallet", "type": "cash", "currency": "BOB", "date": "2026-11-01"}, nil, &wallet)
	c.json("POST", "/v1/accounts", map[string]any{"name": "Old", "type": "cash", "currency": "BOB", "date": "2026-11-01"}, nil, &old)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Food", "currency": "BOB"}, nil, &food)
	c.json("POST", "/v1/transactions", map[string]any{"account_id": bank["id"], "category_id": food["id"], "amount": -100, "date": "2026-12-01"}, nil, &spend)
	c.json("POST", "/v1/tokens", map[string]string{"name": "t"}, nil, &tok)
	c.json("POST", "/v1/notes", map[string]string{"text": "pan 10 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft)
	oldPath := "/v1/accounts/" + itoa(int64(old["id"].(float64)))
	if st := c.json("PATCH", oldPath, map[string]any{"closed": true}, nil, nil); st != 200 {
		t.Fatalf("close %d", st)
	}
	bankPath := "/v1/accounts/" + itoa(int64(bank["id"].(float64)))
	spendPath := "/v1/transactions/" + itoa(int64(spend["id"].(float64)))
	confirmPath := "/v1/drafts/" + itoa(int64(draft["id"].(float64))) + "/confirm"

	type write struct {
		name, method, path string
		body               map[string]any
	}
	writes := []write{
		{"spend from closed", "POST", "/v1/transactions", map[string]any{"account_id": old["id"], "category_id": food["id"], "amount": -500, "date": "2026-12-05"}},
		{"move a spend into closed", "PATCH", spendPath, map[string]any{"account_id": old["id"]}},
		{"transfer into closed", "POST", "/v1/transfers", map[string]any{"from_account_id": bank["id"], "to_account_id": old["id"], "amount": 500, "date": "2026-12-05"}},
		{"transfer out of closed", "POST", "/v1/transfers", map[string]any{"from_account_id": old["id"], "to_account_id": bank["id"], "amount": 500, "date": "2026-12-05"}},
		{"reconcile closed", "POST", oldPath + "/reconcile", map[string]any{"balance": 500, "date": "2026-12-05"}},
		{"confirm into closed", "POST", confirmPath, map[string]any{"account_id": old["id"], "category_id": food["id"], "amount": 1000, "date": "2026-12-05"}},
	}
	for _, date := range []string{"31/12/2026", "2026-02-30", "2026-2-3", "soon"} {
		writes = append(writes,
			write{"account on " + date, "POST", "/v1/accounts", map[string]any{"name": "New", "type": "cash", "currency": "BOB", "starting_balance": 500, "date": date}},
			write{"spend on " + date, "POST", "/v1/transactions", map[string]any{"account_id": bank["id"], "category_id": food["id"], "amount": -500, "date": date}},
			write{"edit to " + date, "PATCH", spendPath, map[string]any{"date": date}},
			write{"transfer on " + date, "POST", "/v1/transfers", map[string]any{"from_account_id": bank["id"], "to_account_id": wallet["id"], "amount": 500, "date": date}},
			write{"reconcile on " + date, "POST", bankPath + "/reconcile", map[string]any{"balance": 500, "date": date}},
			write{"confirm on " + date, "POST", confirmPath, map[string]any{"account_id": bank["id"], "category_id": food["id"], "amount": 1000, "date": date}},
		)
	}
	before := ledgerState(c)
	for _, w := range writes {
		var out map[string]any
		if st := c.json(w.method, w.path, w.body, nil, &out); st != 400 {
			t.Errorf("%s: %d %v, want 400", w.name, st, out)
		}
		if after := ledgerState(c); after != before {
			t.Errorf("%s changed the ledger:\n%s\n%s", w.name, before, after)
			before = after
		}
	}

	c.json("PATCH", oldPath, map[string]any{"closed": false}, nil, nil)
	if st := c.json("POST", "/v1/transfers", map[string]any{"from_account_id": bank["id"], "to_account_id": old["id"], "amount": 500}, nil, nil); st != 201 {
		t.Fatalf("transfer into a reopened account, dated today: %d", st)
	}
}

func TestReconcilingTwiceAtOnceAdjustsOnce(t *testing.T) {
	_, app := setupApp(t, jev.Fake{})
	ctx := app.Context(t.Context())
	budget := budgetOf(t, ctx, member(t, ctx, "alice@example.com"))
	bank, err := ledger.CreateAccount(ctx, budget, "Bank", "checking", "BOB", 5000, "2026-11-01")
	if err != nil {
		t.Fatal(err)
	}
	for round := range 30 {
		target := int64(10000 * (round + 1))
		start := make(chan struct{})
		var done sync.WaitGroup
		for range 4 {
			done.Go(func() {
				<-start
				if err := ledger.Reconcile(ctx, budget, bank.ID, target, ""); err != nil {
					t.Error(err)
				}
			})
		}
		close(start)
		done.Wait()
		account, err := ledger.GetAccount(ctx, budget, bank.ID)
		if err != nil {
			t.Fatal(err)
		}
		if account.Balance != target {
			t.Fatalf("round %d: balance %d, want %d", round, account.Balance, target)
		}
	}
}

func TestASharedBudgetsHistoryStaysOutOfJevsRequest(t *testing.T) {
	var criteria map[string]string
	ts, app := setupApp(t, recordCriteria{choice: "Food (BOB)", criteria: &criteria})
	owner := loginAdmin(t, ts)
	var bank, group, food, me map[string]any
	owner.json("POST", "/v1/accounts", map[string]any{"name": "Bank", "type": "checking", "currency": "BOB", "starting_balance": 5000, "date": "2026-11-01"}, nil, &bank)
	owner.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	owner.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Food", "currency": "BOB"}, nil, &food)
	owner.json("POST", "/v1/transactions", map[string]any{"account_id": bank["id"], "category_id": food["id"], "amount": -100, "date": "2026-11-02", "memo": "private dinner"}, nil, nil)
	owner.json("GET", "/v1/me", nil, nil, &me)

	suggest := func() any {
		var out map[string]any
		criteria = nil
		if st := owner.json("POST", "/v1/suggest", map[string]string{"text": "lunch", "currency": "BOB"}, nil, &out); st != 200 {
			t.Fatalf("suggest %d", st)
		}
		return out["category_id"]
	}
	if suggest(); !strings.Contains(criteria["Food (BOB)"], "private dinner") {
		t.Fatalf("own budget: %v, want its history", criteria)
	}

	ctx := app.Context(t.Context())
	alice := int64(me["id"].(float64))
	bob := member(t, ctx, "bob@example.com")
	budget, err := ledger.FirstBudget(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := ledger.Invite(ctx, alice, budget.ID, bob.Email, ledger.AccessEdit, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.AcceptInvitation(ctx, bob.ID, invitation); err != nil {
		t.Fatal(err)
	}
	if got := suggest(); got != food["id"] {
		t.Fatalf("shared budget: suggested %v, want %v", got, food["id"])
	}
	if got := criteria["Food (BOB)"]; got != "Food expenses in BOB" {
		t.Fatalf("shared budget sent %q, want only the category", got)
	}
}
