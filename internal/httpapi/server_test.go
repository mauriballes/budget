package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/db"
	"github.com/mauriballes/budget/internal/jev"
	"github.com/mauriballes/budget/internal/ledger"
)

func setup(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	conn, err := db.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	srv := &Server{
		Auth:       &auth.Store{DB: conn, AdminEmail: "admin@example.com"},
		Ledger:     &ledger.Store{DB: conn},
		Classifier: jev.Fake{Choice: "Groceries (BOB)"},
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any, headers map[string]string) *http.Response {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, r)
	if err != nil {
		c.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp
}

func (c *client) json(method, path string, body any, headers map[string]string, dest any) int {
	c.t.Helper()
	resp := c.do(method, path, body, headers)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if dest != nil && len(b) > 0 {
		if err := json.Unmarshal(b, dest); err != nil {
			c.t.Fatalf("%s %s: decode %s: %v", method, path, b, err)
		}
	}
	return resp.StatusCode
}

func TestHealthz(t *testing.T) {
	ts := setup(t)
	c := newClient(t, ts.URL)
	resp := c.do(http.MethodGet, "/healthz", nil, nil)
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("got %d", resp.StatusCode)
	}
}

func TestPendingCannotLogin(t *testing.T) {
	ts := setup(t)
	c := newClient(t, ts.URL)
	var u map[string]any
	if st := c.json("POST", "/v1/auth/register", map[string]string{"email": "a@b.com", "password": "password1"}, nil, &u); st != 201 {
		t.Fatalf("register %d", st)
	}
	if u["status"] != "pending" {
		t.Fatalf("status %v", u["status"])
	}
	st := c.json("POST", "/v1/auth/login", map[string]string{"email": "a@b.com", "password": "password1"}, nil, &u)
	if st != 403 {
		t.Fatalf("login pending got %d", st)
	}
}

func TestAdminAutoApproveAndIsolation(t *testing.T) {
	ts := setup(t)
	admin := newClient(t, ts.URL)
	var u map[string]any
	if st := admin.json("POST", "/v1/auth/register", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u); st != 201 {
		t.Fatalf("register admin %d", st)
	}
	if u["is_admin"] != true || u["status"] != "active" {
		t.Fatalf("admin %+v", u)
	}
	if st := admin.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u); st != 200 {
		t.Fatalf("login %d", st)
	}

	other := newClient(t, ts.URL)
	if st := other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u); st != 201 {
		t.Fatalf("register other %d", st)
	}
	otherID := int64(u["id"].(float64))
	if st := admin.json("POST", "/v1/admin/users/"+itoa(otherID)+"/approve", map[string]any{}, nil, &u); st != 200 {
		t.Fatalf("approve %d", st)
	}
	if st := other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u); st != 200 {
		t.Fatalf("other login %d", st)
	}

	var acct map[string]any
	if st := admin.json("POST", "/v1/accounts", map[string]any{
		"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01",
	}, nil, &acct); st != 201 {
		t.Fatalf("account %d", st)
	}
	adminAcct := int64(acct["id"].(float64))

	st := other.json("GET", "/v1/accounts/"+itoa(adminAcct)+"/transactions", nil, nil, &u)
	if st != 404 {
		t.Fatalf("other saw admin txns: %d %+v", st, u)
	}
}

func TestAssignRTAAndCover(t *testing.T) {
	ts := setup(t)
	c := newClient(t, ts.URL)
	var u map[string]any
	c.json("POST", "/v1/auth/register", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u)

	var acct map[string]any
	c.json("POST", "/v1/accounts", map[string]any{
		"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01",
	}, nil, &acct)
	acctID := int64(acct["id"].(float64))

	var group map[string]any
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	gid := int64(group["id"].(float64))

	var groc, dining map[string]any
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Dining", "currency": "BOB"}, nil, &dining)
	grocID := int64(groc["id"].(float64))
	diningID := int64(dining["id"].(float64))

	c.json("POST", "/v1/assign", map[string]any{"category_id": grocID, "month": "2026-11", "amount": 4000}, nil, &u)
	c.json("POST", "/v1/assign", map[string]any{"category_id": diningID, "month": "2026-11", "amount": 3000}, nil, &u)

	var plan map[string]any
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	rta := plan["ready_to_assign"].([]any)
	bob := rta[0].(map[string]any)
	if int64(bob["amount"].(float64)) != 3000 {
		t.Fatalf("RTA BOB want 3000 got %v", bob["amount"])
	}

	var tok map[string]any
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	token := tok["token"].(string)

	var draft map[string]any
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, map[string]string{"Authorization": "Bearer " + token}, &draft); st != 201 {
		t.Fatalf("note %d %+v", st, draft)
	}
	if draft["suggested_category_id"] == nil {
		t.Fatalf("expected jev suggestion: %+v", draft)
	}
	draftID := int64(draft["id"].(float64))
	amount := int64(draft["amount"].(float64))
	if amount != 5000 {
		t.Fatalf("parsed amount %d", amount)
	}

	var conf map[string]any
	if st := c.json("POST", "/v1/drafts/"+itoa(draftID)+"/confirm", map[string]any{
		"account_id":             acctID,
		"category_id":            grocID,
		"amount":                 5000,
		"date":                   "2026-11-10",
		"cover_from_category_id": diningID,
	}, nil, &conf); st != 200 {
		t.Fatalf("confirm %d %+v", st, conf)
	}
	if conf["overspent"] != false {
		t.Fatalf("after cover still overspent: %+v", conf)
	}

	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	groups := plan["groups"].([]any)
	g0 := groups[0].(map[string]any)
	cats := g0["categories"].([]any)
	var grocAvail, diningAvail int64
	for _, raw := range cats {
		cat := raw.(map[string]any)
		switch cat["name"] {
		case "Groceries":
			grocAvail = int64(cat["available"].(float64))
		case "Dining":
			diningAvail = int64(cat["available"].(float64))
		}
	}
	if grocAvail != 0 {
		t.Fatalf("groceries available %d want 0", grocAvail)
	}
	if diningAvail != 2000 {
		t.Fatalf("dining available %d want 2000", diningAvail)
	}
}

func TestSameCurrencyTransferAndCrossCurrencyRejected(t *testing.T) {
	ts := setup(t)
	c := newClient(t, ts.URL)
	var u map[string]any
	c.json("POST", "/v1/auth/register", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u)

	var bob, usd, sav map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "BOB", "type": "checking", "currency": "BOB", "starting_balance": 5000, "date": "2026-11-01"}, nil, &bob)
	c.json("POST", "/v1/accounts", map[string]any{"name": "USD", "type": "checking", "currency": "USD", "starting_balance": 1000, "date": "2026-11-01"}, nil, &usd)
	c.json("POST", "/v1/accounts", map[string]any{"name": "Save", "type": "savings", "currency": "BOB", "starting_balance": 0, "date": "2026-11-01"}, nil, &sav)

	st := c.json("POST", "/v1/transfers", map[string]any{
		"from_account_id": bob["id"], "to_account_id": usd["id"], "amount": 100, "date": "2026-11-02",
	}, nil, &u)
	if st != 400 {
		t.Fatalf("cross-currency transfer got %d", st)
	}
	if st := c.json("POST", "/v1/transfers", map[string]any{
		"from_account_id": bob["id"], "to_account_id": sav["id"], "amount": 1500, "date": "2026-11-02",
	}, nil, &u); st != 201 {
		t.Fatalf("same-currency transfer %d %+v", st, u)
	}
	var accts []map[string]any
	c.json("GET", "/v1/accounts", nil, nil, &accts)
	byName := map[string]int64{}
	for _, a := range accts {
		byName[a["name"].(string)] = int64(a["balance"].(float64))
	}
	if byName["BOB"] != 3500 || byName["Save"] != 1500 {
		t.Fatalf("balances %+v", byName)
	}
}

func TestAgentTokenCannotTouchOtherUser(t *testing.T) {
	ts := setup(t)
	admin := newClient(t, ts.URL)
	var u map[string]any
	admin.json("POST", "/v1/auth/register", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u)
	admin.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u)

	other := newClient(t, ts.URL)
	other.json("POST", "/v1/auth/register", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u)
	oid := int64(u["id"].(float64))
	admin.json("POST", "/v1/admin/users/"+itoa(oid)+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u)

	var tok map[string]any
	other.json("POST", "/v1/tokens", map[string]string{"name": "x"}, nil, &tok)
	token := tok["token"].(string)

	var acct map[string]any
	admin.json("POST", "/v1/accounts", map[string]any{"name": "A", "type": "cash", "currency": "BOB", "starting_balance": 100, "date": "2026-11-01"}, nil, &acct)

	st := admin.json("POST", "/v1/notes", map[string]any{"text": "x 10 bs", "account_id": acct["id"]}, map[string]string{"Authorization": "Bearer " + token}, &u)
	if st != 404 && st != 400 {
		t.Fatalf("other token used admin account: %d %+v", st, u)
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
