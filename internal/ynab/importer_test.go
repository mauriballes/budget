package ynab

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/db"
	"github.com/mauriballes/budget/internal/ledger"
)

// testdata/plan.json: Jan-Mar 2026, imported on 2026-03-15 (March is current).
// Expected values below are worked out by hand from the fixture:
//   - Bank: +1000.00 -300.00 +20.00 -50.00 -100.00(coop) -50.00(RTA) -4000.00 -300.00 = 2250.00
//   - Food overspends February by 2800.00, so March gets a 2800.00 catch-up.
//   - Rent overspends March (current) by 300.00: stays red, no catch-up.
//   - Ready to Assign = 1000.00 - 50.00 - assigned 4600.00 - catch-up 2800.00 = 2550.00.
var march = time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)

func setup(t *testing.T) (*ledger.Store, *auth.Store) {
	t.Helper()
	conn, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return &ledger.Store{DB: conn}, &auth.Store{DB: conn, AdminEmail: "a@example.com"}
}

func user(t *testing.T, as *auth.Store, email string) int64 {
	t.Helper()
	u, err := as.Register(email, "password1")
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// fetch serves the fixture (optionally changed) through a fake YNAB API.
func fetch(t *testing.T, change func(*Plan)) *Plan {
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
	c := NewClient("tok")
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
	st, as := setup(t)
	uid := user(t, as, "me@example.com")
	rep, err := Import(st, uid, []*Plan{fetch(t, nil)}, march, false)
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

	accts, _ := st.ListAccounts(uid)
	if len(accts) != 2 || accts[0].Name != "Bank" || accts[0].Balance != 225000/10 || accts[0].Closed ||
		accts[1].Name != "Wallet" || !accts[1].Closed || accts[1].Balance != 0 {
		t.Fatalf("accounts: %+v", accts)
	}
	plan, _ := st.Plan(uid, "2026-03")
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
	// One transfer pair, not two; the coop transfer is a plain Old outflow.
	txns, _ := st.ListTransactions(uid, accts[0].ID)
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

	// Running it again is refused and changes nothing.
	if _, err := Import(st, uid, []*Plan{fetch(t, nil)}, march, false); err == nil {
		t.Fatal("second import into a non-empty user succeeded")
	}
	if again, _ := st.ListAccounts(uid); len(again) != 2 {
		t.Fatalf("refused import wrote accounts: %+v", again)
	}
}

func TestImportWritesNothingUnlessItAllMatches(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Plan)
		dry    bool
		err    error
	}{
		{"dry run", nil, true, nil},
		{"one YNAB balance off by a cent", func(p *Plan) { p.Months[0].Categories[0].Balance += 10 }, false, ErrMismatch},
		{"split transaction", func(p *Plan) { p.Subtransactions = []Subtransaction{{ID: "s1"}} }, false, nil},
		{"credit card account", func(p *Plan) { p.Accounts[0].Type = "creditCard" }, false, nil},
		{"fraction of a cent", func(p *Plan) { p.Transactions[1].Amount = -300005 }, false, nil},
		{"fraction of a cent in an account balance", func(p *Plan) { p.Accounts[1].Balance = 1 }, false, nil},
		{"fraction of a cent in a category balance", func(p *Plan) { p.Months[2].Categories[2].Balance = 1 }, false, nil},
		{"fraction of a cent in Ready to Assign", func(p *Plan) { p.Months[2].ToBeBudgeted += 1 }, false, nil},
		{"no months", func(p *Plan) { p.Months = nil }, false, nil},
		{"current month missing", func(p *Plan) { p.Months = p.Months[:2] }, false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, as := setup(t)
			uid := user(t, as, "me@example.com")
			rep, err := Import(st, uid, []*Plan{fetch(t, tc.change)}, march, tc.dry)
			if tc.dry {
				if err != nil || rep.Committed {
					t.Fatalf("dry run: %v %+v", err, rep)
				}
			} else if err == nil || (tc.err != nil && !errors.Is(err, tc.err)) {
				t.Fatalf("want error %v, got %v", tc.err, err)
			}
			if has, _ := st.HasData(uid); has {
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
	c := NewClient("tok")
	c.BaseURL = ts.URL
	if _, err := c.ListPlans(); err == nil || !strings.Contains(err.Error(), "too_many_requests") {
		t.Fatalf("want YNAB's error, got %v", err)
	}
}

// Each side of a transfer keeps its own YNAB memo, whichever row comes first.
func TestTransferKeepsEachSidesMemo(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		st, as := setup(t)
		uid := user(t, as, "me@example.com")
		p := fetch(t, func(p *Plan) {
			out, in := "sent to wallet", "cash from bank"
			p.Transactions[3].Memo, p.Transactions[4].Memo = &out, &in // t4 bank side, t5 wallet side
			if reversed {
				p.Transactions[3], p.Transactions[4] = p.Transactions[4], p.Transactions[3]
			}
		})
		if _, err := Import(st, uid, []*Plan{p}, march, false); err != nil {
			t.Fatal(err)
		}
		accts, _ := st.ListAccounts(uid)
		memoOf := func(acct int64) string {
			txns, _ := st.ListTransactions(uid, acct)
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
