package feature_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"app/bootstrap"
	"app/internal/jev"
	"app/services"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

var errJevDown = errors.New("jev down")

func setup(t *testing.T) *httptest.Server {
	t.Helper()
	return setupClassifier(t, jev.Fake{})
}

func setupClassifier(t *testing.T, c jev.Classifier) *httptest.Server {
	t.Helper()
	ts, _ := setupApp(t, c)
	return ts
}

func setupApp(t *testing.T, c jev.Classifier) (*httptest.Server, *laravel.App) {
	t.Helper()
	options := bootstrap.Options()
	options.Env = config.NewEnv(map[string]string{
		"APP_ENV":       "testing",
		"APP_KEY":       "base64:Cu95C7t/sCN3hAxsvkUbzRLHKdvZ0FSI/t8W8GpnMFo=",
		"BCRYPT_ROUNDS": "4",
		"DATA_DIR":      t.TempDir(),
		"LOG_LEVEL":     "error",
	})
	options.Services = laravel.BuildServices(func(*config.Env, *laravel.App) services.Services {
		return services.Services{AdminEmail: "admin@example.com", Classifier: c}
	})
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	var out bytes.Buffer
	if err := app.Call(context.Background(), console.New(nil, &out, &out), "migrate", "--force"); err != nil {
		t.Fatalf("migrate: %v\n%s", err, out.String())
	}
	ts := httptest.NewServer(app)
	t.Cleanup(ts.Close)
	return ts, app
}

func loginAdmin(t *testing.T, ts *httptest.Server) *client {
	t.Helper()
	c := newClient(t, ts.URL)
	var u map[string]any
	if st := c.json("POST", "/v1/auth/register", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u); st != 201 {
		t.Fatalf("register admin %d", st)
	}
	if st := c.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &u); st != 200 {
		t.Fatalf("login admin %d", st)
	}
	return c
}

func rtaOf(plan map[string]any, cur string) int64 {
	for _, raw := range plan["ready_to_assign"].([]any) {
		b := raw.(map[string]any)
		if b["currency"] == cur {
			return int64(b["amount"].(float64))
		}
	}
	return 0
}

func catAvail(plan map[string]any, name string) int64 {
	for _, g := range plan["groups"].([]any) {
		for _, raw := range g.(map[string]any)["categories"].([]any) {
			cat := raw.(map[string]any)
			if cat["name"] == name {
				return int64(cat["available"].(float64))
			}
		}
	}
	return 0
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
	if method != http.MethodGet {
		if token := c.xsrf(); token != "" {
			req.Header.Set("X-XSRF-TOKEN", token)
		}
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

func (c *client) xsrf() string {
	base, _ := url.Parse(c.base)
	for range 2 {
		for _, cookie := range c.http.Jar.Cookies(base) {
			if cookie.Name == "XSRF-TOKEN" {
				token, _ := url.QueryUnescape(cookie.Value)
				return token
			}
		}
		resp, err := c.http.Get(c.base + "/")
		if err != nil {
			c.t.Fatal(err)
		}
		resp.Body.Close()
	}
	return ""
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
	ts := setupClassifier(t, jev.Fake{Choice: "Groceries (BOB)"})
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
	var plan map[string]any
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	if rtaOf(plan, "BOB") != 5000 || rtaOf(plan, "USD") != 1000 {
		t.Fatalf("transfer moved RTA BOB=%d USD=%d", rtaOf(plan, "BOB"), rtaOf(plan, "USD"))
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

	var list []map[string]any
	other.json("GET", "/v1/tokens", nil, nil, &list)
	if len(list) != 1 || list[0]["name"] != "x" || !strings.HasPrefix(token, list[0]["prefix"].(string)) || list[0]["id"] == nil {
		t.Fatalf("token list shape: %+v", list)
	}
	admin.json("GET", "/v1/tokens", nil, nil, &list)
	if len(list) != 0 {
		t.Fatalf("admin sees other's tokens: %+v", list)
	}

	var acct map[string]any
	admin.json("POST", "/v1/accounts", map[string]any{"name": "A", "type": "cash", "currency": "BOB", "starting_balance": 100, "date": "2026-11-01"}, nil, &acct)

	st := admin.json("POST", "/v1/notes", map[string]any{"text": "x 10 bs", "account_id": acct["id"]}, map[string]string{"Authorization": "Bearer " + token}, &u)
	if st != 404 && st != 400 {
		t.Fatalf("other token used admin account: %d %+v", st, u)
	}
}

func TestCookieCannotPostNotes(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var u map[string]any
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, nil, &u); st != 401 {
		t.Fatalf("session cookie on notes got %d %+v", st, u)
	}
	var tok map[string]any
	if st := c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok); st != 201 {
		t.Fatalf("token %d", st)
	}
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &u); st != 201 {
		t.Fatalf("bearer notes %d %+v", st, u)
	}
}

func TestNonAdminForbiddenOnAdminRoutes(t *testing.T) {
	ts := setup(t)
	admin := loginAdmin(t, ts)
	other := newClient(t, ts.URL)
	var u map[string]any
	if st := other.json("POST", "/v1/auth/register", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u); st != 201 {
		t.Fatalf("register %d", st)
	}
	oid := int64(u["id"].(float64))
	if st := admin.json("POST", "/v1/admin/users/"+itoa(oid)+"/approve", map[string]any{}, nil, &u); st != 200 {
		t.Fatalf("approve %d", st)
	}
	if st := other.json("POST", "/v1/auth/login", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u); st != 200 {
		t.Fatalf("login %d", st)
	}
	if st := other.json("GET", "/v1/admin/users", nil, nil, &u); st != 403 {
		t.Fatalf("list users %d %+v", st, u)
	}
	if st := other.json("POST", "/v1/admin/users/"+itoa(oid)+"/approve", map[string]any{}, nil, &u); st != 403 {
		t.Fatalf("approve as non-admin %d %+v", st, u)
	}
}

func TestRejectBlocksLogin(t *testing.T) {
	ts := setup(t)
	admin := loginAdmin(t, ts)
	other := newClient(t, ts.URL)
	var u map[string]any
	if st := other.json("POST", "/v1/auth/register", map[string]string{"email": "r@example.com", "password": "password1"}, nil, &u); st != 201 {
		t.Fatalf("register %d", st)
	}
	oid := int64(u["id"].(float64))
	if st := admin.json("POST", "/v1/admin/users/"+itoa(oid)+"/reject", map[string]any{}, nil, &u); st != 200 {
		t.Fatalf("reject %d", st)
	}
	if st := other.json("POST", "/v1/auth/login", map[string]string{"email": "r@example.com", "password": "password1"}, nil, &u); st != 403 {
		t.Fatalf("rejected login %d %+v", st, u)
	}
}

func TestDualCurrencyPlanAndTypedOutflow(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var bob, usd, group, groc, amaz, plan, txn map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "BOB", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &bob)
	c.json("POST", "/v1/accounts", map[string]any{"name": "USD", "type": "checking", "currency": "USD", "starting_balance": 5000, "date": "2026-11-01"}, nil, &usd)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	gid := int64(group["id"].(float64))
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Amazon", "currency": "USD"}, nil, &amaz)
	c.json("POST", "/v1/assign", map[string]any{"category_id": groc["id"], "month": "2026-11", "amount": 4000}, nil, &plan)
	c.json("POST", "/v1/assign", map[string]any{"category_id": amaz["id"], "month": "2026-11", "amount": 2000}, nil, &plan)
	if st := c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan); st != 200 {
		t.Fatalf("plan %d", st)
	}
	if rtaOf(plan, "BOB") != 6000 || rtaOf(plan, "USD") != 3000 {
		t.Fatalf("RTA BOB=%d USD=%d", rtaOf(plan, "BOB"), rtaOf(plan, "USD"))
	}
	if st := c.json("POST", "/v1/transactions", map[string]any{
		"account_id": bob["id"], "category_id": groc["id"], "amount": -1000, "date": "2026-11-10",
	}, nil, &txn); st != 201 {
		t.Fatalf("txn %d %+v", st, txn)
	}
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	if catAvail(plan, "Groceries") != 3000 {
		t.Fatalf("groceries available %d", catAvail(plan, "Groceries"))
	}
	if catAvail(plan, "Amazon") != 2000 {
		t.Fatalf("amazon available %d want 2000", catAvail(plan, "Amazon"))
	}
	if rtaOf(plan, "BOB") != 6000 || rtaOf(plan, "USD") != 3000 {
		t.Fatalf("RTA after spend BOB=%d USD=%d", rtaOf(plan, "BOB"), rtaOf(plan, "USD"))
	}
}

func TestConfirmWithoutCoverOverspends(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, group, groc, dining, tok, draft, conf, plan map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	gid := int64(group["id"].(float64))
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Dining", "currency": "BOB"}, nil, &dining)
	c.json("POST", "/v1/assign", map[string]any{"category_id": groc["id"], "month": "2026-11", "amount": 4000}, nil, &plan)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft); st != 201 {
		t.Fatalf("note %d %+v", st, draft)
	}
	if st := c.json("POST", "/v1/drafts/"+itoa(int64(draft["id"].(float64)))+"/confirm", map[string]any{
		"account_id": acct["id"], "category_id": groc["id"], "amount": 5000, "date": "2026-11-10",
	}, nil, &conf); st != 200 {
		t.Fatalf("confirm %d %+v", st, conf)
	}
	if conf["overspent"] != true {
		t.Fatalf("want overspent: %+v", conf)
	}
	if int64(conf["available"].(float64)) != -1000 {
		t.Fatalf("available %v want -1000", conf["available"])
	}
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	if catAvail(plan, "Groceries") != -1000 {
		t.Fatalf("groceries %d", catAvail(plan, "Groceries"))
	}
	if catAvail(plan, "Dining") != 0 {
		t.Fatalf("dining should be untouched %d", catAvail(plan, "Dining"))
	}
}

func TestDismissDraftPostsNothing(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, tok, draft, plan map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft); st != 201 {
		t.Fatalf("note %d %+v", st, draft)
	}
	id := itoa(int64(draft["id"].(float64)))
	if st := c.json("DELETE", "/v1/drafts/"+id, nil, nil, nil); st != 204 && st != 200 {
		t.Fatalf("delete %d", st)
	}
	var drafts []any
	c.json("GET", "/v1/drafts", nil, nil, &drafts)
	if len(drafts) != 0 {
		t.Fatalf("drafts leftover %+v", drafts)
	}
	var txns []any
	c.json("GET", "/v1/accounts/"+itoa(int64(acct["id"].(float64)))+"/transactions", nil, nil, &txns)
	if len(txns) != 1 {
		t.Fatalf("want only starting balance, got %d %+v", len(txns), txns)
	}
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	if rtaOf(plan, "BOB") != 10000 {
		t.Fatalf("RTA %d", rtaOf(plan, "BOB"))
	}
}

func TestJevDownDraftLands(t *testing.T) {
	ts := setupClassifier(t, jev.Fake{Err: errJevDown})
	c := loginAdmin(t, ts)
	var group, groc, tok, draft map[string]any
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft); st != 201 {
		t.Fatalf("note %d %+v", st, draft)
	}
	if draft["suggested_category_id"] != nil {
		t.Fatalf("want null suggestion: %+v", draft)
	}
	if draft["parse_error"] != nil {
		t.Fatalf("parse_error %+v", draft["parse_error"])
	}
}

func TestParseErrorDraft(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, tok, draft map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "no amount here bob"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft); st != 201 {
		t.Fatalf("note %d %+v", st, draft)
	}
	if draft["parse_error"] == nil || draft["amount"] != nil {
		t.Fatalf("want parse_error and null amount: %+v", draft)
	}
	var txns []any
	c.json("GET", "/v1/accounts/"+itoa(int64(acct["id"].(float64)))+"/transactions", nil, nil, &txns)
	if len(txns) != 1 {
		t.Fatalf("silently posted: %+v", txns)
	}
}

func TestReconcileAdjustsRTANotCategories(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, group, groc, plan, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/assign", map[string]any{"category_id": groc["id"], "month": "2026-11", "amount": 4000}, nil, &plan)
	if st := c.json("POST", "/v1/accounts/"+itoa(int64(acct["id"].(float64)))+"/reconcile", map[string]any{"balance": 8000, "date": "2026-11-02"}, nil, &out); st != 200 {
		t.Fatalf("reconcile %d %+v", st, out)
	}
	if int64(out["balance"].(float64)) != 8000 {
		t.Fatalf("balance %v", out["balance"])
	}
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	if rtaOf(plan, "BOB") != 4000 {
		t.Fatalf("RTA after reconcile %d want 4000", rtaOf(plan, "BOB"))
	}
	if catAvail(plan, "Groceries") != 4000 {
		t.Fatalf("groceries available %d want 4000", catAvail(plan, "Groceries"))
	}
}

func TestLeftoverRollsToNextMonth(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, group, groc, plan map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/assign", map[string]any{"category_id": groc["id"], "month": "2026-11", "amount": 4000}, nil, &plan)
	c.json("GET", "/v1/plan?month=2026-12", nil, nil, &plan)
	if catAvail(plan, "Groceries") != 4000 {
		t.Fatalf("December available %d want 4000", catAvail(plan, "Groceries"))
	}
}

func TestIsolationHidesDrafts(t *testing.T) {
	ts := setup(t)
	admin := loginAdmin(t, ts)
	other := newClient(t, ts.URL)
	var u, tok, draft map[string]any
	admin.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	admin.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft)
	if st := other.json("POST", "/v1/auth/register", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u); st != 201 {
		t.Fatalf("register %d", st)
	}
	oid := int64(u["id"].(float64))
	admin.json("POST", "/v1/admin/users/"+itoa(oid)+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u)
	var drafts []any
	if st := other.json("GET", "/v1/drafts", nil, nil, &drafts); st != 200 {
		t.Fatalf("drafts %d", st)
	}
	if len(drafts) != 0 {
		t.Fatalf("other saw admin drafts %+v", drafts)
	}
	var conf map[string]any
	if st := other.json("POST", "/v1/drafts/"+itoa(int64(draft["id"].(float64)))+"/confirm", map[string]any{
		"account_id": 1, "category_id": 1, "amount": 5000, "date": "2026-11-10",
	}, nil, &conf); st != 404 {
		t.Fatalf("confirm other draft %d %+v", st, conf)
	}
}

func TestConfirmTwiceConflicts(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, group, groc, tok, draft, conf map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Checking", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/assign", map[string]any{"category_id": groc["id"], "month": "2026-11", "amount": 4000}, nil, &conf)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 40 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft)
	body := map[string]any{"account_id": acct["id"], "category_id": groc["id"], "amount": 4000, "date": "2026-11-10"}
	path := "/v1/drafts/" + itoa(int64(draft["id"].(float64))) + "/confirm"
	if st := c.json("POST", path, body, nil, &conf); st != 200 {
		t.Fatalf("first confirm %d %+v", st, conf)
	}
	if st := c.json("POST", path, body, nil, &conf); st != 409 {
		t.Fatalf("second confirm %d %+v", st, conf)
	}
	var txns []any
	c.json("GET", "/v1/accounts/"+itoa(int64(acct["id"].(float64)))+"/transactions", nil, nil, &txns)
	if len(txns) != 2 {
		t.Fatalf("want starting + one outflow, got %d %+v", len(txns), txns)
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

func TestCoverEndpoint(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var bob, group, groc, dining, travel, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "BOB", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &bob)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	gid := group["id"]
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Dining", "currency": "BOB"}, nil, &dining)
	c.json("POST", "/v1/categories", map[string]any{"group_id": gid, "name": "Travel", "currency": "USD"}, nil, &travel)
	c.json("POST", "/v1/assign", map[string]any{"category_id": groc["id"], "month": "2026-11", "amount": 1000}, nil, &out)
	c.json("POST", "/v1/assign", map[string]any{"category_id": dining["id"], "month": "2026-11", "amount": 3000}, nil, &out)
	c.json("POST", "/v1/transactions", map[string]any{"account_id": bob["id"], "category_id": groc["id"], "amount": -2500, "date": "2026-11-10"}, nil, &out)

	avail := func() (int64, int64) {
		var plan map[string]any
		c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
		return catAvail(plan, "Groceries"), catAvail(plan, "Dining")
	}
	if g, d := avail(); g != -1500 || d != 3000 {
		t.Fatalf("before cover groceries=%d dining=%d", g, d)
	}

	other := newClient(t, ts.URL)
	var u map[string]any
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(int64(u["id"].(float64)))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	var og, oc map[string]any
	other.json("POST", "/v1/category-groups", map[string]string{"name": "Mine"}, nil, &og)
	other.json("POST", "/v1/categories", map[string]any{"group_id": og["id"], "name": "Mine", "currency": "BOB"}, nil, &oc)

	rejected := []struct {
		name   string
		by     *client
		body   map[string]any
		status int
	}{
		{"cross currency", c, map[string]any{"from_category_id": travel["id"], "to_category_id": groc["id"], "month": "2026-11", "amount": 1500}, 400},
		{"same category", c, map[string]any{"from_category_id": groc["id"], "to_category_id": groc["id"], "month": "2026-11", "amount": 1500}, 400},
		{"zero amount", c, map[string]any{"from_category_id": dining["id"], "to_category_id": groc["id"], "month": "2026-11", "amount": 0}, 400},
		{"bad month", c, map[string]any{"from_category_id": dining["id"], "to_category_id": groc["id"], "month": "2026-13-01", "amount": 1500}, 400},
		{"other user moves my money", other, map[string]any{"from_category_id": dining["id"], "to_category_id": groc["id"], "month": "2026-11", "amount": 1500}, 404},
		{"other user pulls from me", other, map[string]any{"from_category_id": dining["id"], "to_category_id": oc["id"], "month": "2026-11", "amount": 1500}, 404},
	}
	for _, tc := range rejected {
		if st := tc.by.json("POST", "/v1/cover", tc.body, nil, &out); st != tc.status {
			t.Fatalf("%s: status %d want %d (%+v)", tc.name, st, tc.status, out)
		}
		if g, d := avail(); g != -1500 || d != 3000 {
			t.Fatalf("%s changed the plan: groceries=%d dining=%d", tc.name, g, d)
		}
	}

	if st := c.json("POST", "/v1/cover", map[string]any{"from_category_id": dining["id"], "to_category_id": groc["id"], "month": "2026-11", "amount": 1500}, nil, &out); st != 200 {
		t.Fatalf("cover %d %+v", st, out)
	}
	if g, d := avail(); g != 0 || d != 1500 {
		t.Fatalf("after cover groceries=%d dining=%d, want 0 and 1500", g, d)
	}
}

func TestRenameAndMoveCategory(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, needs, fun, groc, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "BOB", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &needs)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Fun"}, nil, &fun)
	c.json("POST", "/v1/categories", map[string]any{"group_id": needs["id"], "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/assign", map[string]any{"category_id": groc["id"], "month": "2026-11", "amount": 3000}, nil, &out)
	c.json("POST", "/v1/transactions", map[string]any{"account_id": acct["id"], "category_id": groc["id"], "amount": -1200, "date": "2026-11-10"}, nil, &out)
	path := "/v1/categories/" + itoa(int64(groc["id"].(float64)))

	other := newClient(t, ts.URL)
	var u, og map[string]any
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(int64(u["id"].(float64)))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	other.json("POST", "/v1/category-groups", map[string]string{"name": "Theirs"}, nil, &og)

	state := func() string {
		var cats []map[string]any
		c.json("GET", "/v1/categories", nil, nil, &cats)
		cat := cats[0]
		return fmt.Sprintf("%v/%v/%v/%v", cat["name"], cat["group_id"], cat["currency"], cat["hidden"])
	}
	before := state()
	rejected := []struct {
		name   string
		by     *client
		path   string
		body   map[string]any
		status int
	}{
		{"empty name", c, path, map[string]any{"group_id": fun["id"], "name": "  "}, 400},
		{"empty name with hidden", c, path, map[string]any{"name": "", "hidden": true}, 400},
		{"into another user's group", c, path, map[string]any{"group_id": og["id"], "name": "Food"}, 404},
		{"other user edits my category", other, path, map[string]any{"group_id": og["id"], "name": "Mine"}, 404},
		{"other user renames my group", other, "/v1/category-groups/" + itoa(int64(needs["id"].(float64))), map[string]any{"name": "Mine"}, 404},
		{"empty group name", c, "/v1/category-groups/" + itoa(int64(needs["id"].(float64))), map[string]any{"name": ""}, 400},
	}
	for _, tc := range rejected {
		if st := tc.by.json("PATCH", tc.path, tc.body, nil, &out); st != tc.status {
			t.Fatalf("%s: status %d want %d (%+v)", tc.name, st, tc.status, out)
		}
		if got := state(); got != before {
			t.Fatalf("%s changed the category: %s, was %s", tc.name, got, before)
		}
	}
	var groups []map[string]any
	var plan map[string]any
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	if plan["groups"].([]any)[0].(map[string]any)["name"] != "Needs" {
		t.Fatalf("group renamed by a rejected request: %+v", plan["groups"])
	}

	if st := c.json("PATCH", path, map[string]any{"name": "Food"}, nil, &out); st != 200 {
		t.Fatalf("rename %d %+v", st, out)
	}
	if got, want := state(), fmt.Sprintf("Food/%v/BOB/false", needs["id"]); got != want {
		t.Fatalf("after rename %s want %s", got, want)
	}
	if st := c.json("PATCH", path, map[string]any{"group_id": fun["id"]}, nil, &out); st != 200 {
		t.Fatalf("move %d %+v", st, out)
	}
	if got, want := state(), fmt.Sprintf("Food/%v/BOB/false", fun["id"]); got != want {
		t.Fatalf("after move %s want %s", got, want)
	}
	if st := c.json("PATCH", "/v1/category-groups/"+itoa(int64(fun["id"].(float64))), map[string]any{"name": "Eating"}, nil, &out); st != 200 {
		t.Fatalf("rename group %d %+v", st, out)
	}
	c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
	if got := catAvail(plan, "Food"); got != 1800 {
		t.Fatalf("Food available %d want 1800", got)
	}
	for _, g := range plan["groups"].([]any) {
		groups = append(groups, g.(map[string]any))
	}
	if groups[1]["name"] != "Eating" || len(groups[1]["categories"].([]any)) != 1 || len(groups[0]["categories"].([]any)) != 0 {
		t.Fatalf("groups after move: %+v", groups)
	}
}

func TestMonthlyTarget(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var group, rent, u, out map[string]any
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Rent", "currency": "BOB"}, nil, &rent)
	path := "/v1/categories/" + itoa(int64(rent["id"].(float64)))
	other := newClient(t, ts.URL)
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(int64(u["id"].(float64)))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)

	steps := []struct {
		name   string
		by     *client
		body   map[string]any
		status int
		want   string
	}{
		{"set", c, map[string]any{"target": 50000}, 200, "Rent/50000"},
		{"negative", c, map[string]any{"target": -1}, 400, "Rent/50000"},
		{"another user", other, map[string]any{"target": 100}, 404, "Rent/50000"},
		{"due day", c, map[string]any{"due_day": 31}, 200, "Rent/50000/2026-11-30"},
		{"due day too late", c, map[string]any{"due_day": 32}, 400, "Rent/50000/2026-11-30"},
		{"another user's due day", other, map[string]any{"due_day": 5}, 404, "Rent/50000/2026-11-30"},
		{"rename keeps both", c, map[string]any{"name": "Home"}, 200, "Home/50000/2026-11-30"},
		{"clearing the target clears the due day", c, map[string]any{"target": 0}, 200, "Home/0"},
		{"due day without a target", c, map[string]any{"due_day": 5}, 400, "Home/0"},
	}
	for _, step := range steps {
		if st := step.by.json("PATCH", path, step.body, nil, &out); st != step.status {
			t.Fatalf("%s: status %d want %d (%+v)", step.name, st, step.status, out)
		}
		var plan map[string]any
		c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
		cat := plan["groups"].([]any)[0].(map[string]any)["categories"].([]any)[0].(map[string]any)
		got := fmt.Sprintf("%v/%v", cat["name"], cat["target"])
		if date, ok := cat["due_date"]; ok {
			got += fmt.Sprintf("/%v", date)
		}
		if got != step.want {
			t.Fatalf("%s: plan has %s, want %s", step.name, got, step.want)
		}
		if rta := rtaOf(plan, "BOB"); rta != 0 || cat["assigned"] != 0.0 {
			t.Fatalf("%s moved money: ready to assign %d, assigned %v", step.name, rta, cat["assigned"])
		}
	}
}

func TestGoalCountsMoneyPutIn(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	laPaz := time.FixedZone("America/La_Paz", -4*3600)
	today := time.Now().In(laPaz)
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	month := func(n int) string { return first.AddDate(0, n, 0).Format("2006-01") }

	var group, bank, trip, u, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Bank", "type": "checking", "currency": "BOB", "starting_balance": 5000000, "date": month(-1) + "-01"}, nil, &bank)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Dreams"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Vacation", "currency": "BOB"}, nil, &trip)
	path := "/v1/categories/" + itoa(int64(trip["id"].(float64)))
	other := newClient(t, ts.URL)
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(int64(u["id"].(float64)))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)

	assign := func(m string, amount int64) {
		t.Helper()
		if st := c.json("POST", "/v1/assign", map[string]any{"category_id": trip["id"], "month": m, "amount": amount}, nil, &out); st != 200 {
			t.Fatalf("assign: %d %+v", st, out)
		}
	}
	spend := func(date string, amount int64) {
		t.Helper()
		if st := c.json("POST", "/v1/transactions", map[string]any{"account_id": bank["id"], "category_id": trip["id"], "amount": -amount, "date": date}, nil, &out); st != 201 {
			t.Fatalf("spend: %d %+v", st, out)
		}
	}
	patch := func(by *client, body map[string]any, want int) {
		t.Helper()
		if st := by.json("PATCH", path, body, nil, &out); st != want {
			t.Fatalf("patch %v: status %d want %d (%+v)", body, st, want, out)
		}
	}
	expect := func(m, want string) {
		t.Helper()
		var plan map[string]any
		c.json("GET", "/v1/plan?month="+m, nil, nil, &plan)
		cat := plan["groups"].([]any)[0].(map[string]any)["categories"].([]any)[0].(map[string]any)
		got := "none"
		if p, ok := cat["goal_progress"].(map[string]any); ok {
			got = fmt.Sprintf("saved %.0f, to go %.0f, needed %.0f", p["saved"], p["to_go"], p["needed"])
		}
		if got != want {
			t.Fatalf("%s: %s, want %s", m, got, want)
		}
	}

	assign(month(-1), 1300000)
	spend(month(-1)+"-05", 100000)
	assign(month(0), 500000)
	spend(month(0)+"-01", 500000)

	patch(c, map[string]any{"goal_date": month(6) + "-15"}, 400)
	patch(c, map[string]any{"goal": -1}, 400)
	patch(c, map[string]any{"goal": 2000000, "goal_date": month(-1) + "-15"}, 400)
	patch(c, map[string]any{"goal": 2000000, "goal_date": "June"}, 400)
	patch(c, map[string]any{"goal": 2000000, "target": 100}, 400)
	patch(other, map[string]any{"goal": 2000000}, 404)
	expect(month(0), "none")

	patch(c, map[string]any{"goal": 2000000, "goal_date": month(6) + "-15"}, 200)
	expect(month(0), "saved 1200000, to go 800000, needed 114300")
	expect(month(-1), "none")

	assign(month(0), 100000)
	expect(month(0), "saved 1300000, to go 700000, needed 14300")
	spend(month(0)+"-01", 400000)
	expect(month(0), "saved 1300000, to go 700000, needed 14300")

	expect(month(1), "saved 1300000, to go 700000, needed 116700")
	expect(month(2), "saved 1300000, to go 700000, needed 140000")
	expect(month(6), "saved 1300000, to go 700000, needed 700000")
	expect(month(8), "saved 1300000, to go 700000, needed 700000")

	assign(month(1), 400000)
	expect(month(1), "saved 1700000, to go 300000, needed 0")
	expect(month(2), "saved 1700000, to go 300000, needed 60000")

	patch(c, map[string]any{"name": "Trip", "goal": 2100000}, 200)
	expect(month(2), "saved 1700000, to go 400000, needed 80000")
	patch(c, map[string]any{"target": 100}, 400)
	patch(c, map[string]any{"goal_date": ""}, 200)
	expect(month(2), "saved 1700000, to go 400000, needed 0")
	assign(month(2), 500000)
	expect(month(2), "saved 2200000, to go 0, needed 0")
	patch(c, map[string]any{"goal": 0, "target": 100}, 200)
	expect(month(2), "none")
}

func TestChangePassword(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	other := newClient(t, ts.URL)
	var out map[string]any
	other.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &out)
	var tok map[string]any
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	bearer := map[string]string{"Authorization": "Bearer " + tok["token"].(string)}

	change := func(by *client, cur, next string, h map[string]string) int {
		return by.json("POST", "/v1/me/password", map[string]string{"current_password": cur, "new_password": next}, h, &out)
	}
	if st := change(newClient(t, ts.URL), "password1", "new-password-1", bearer); st != 403 {
		t.Fatalf("agent token changed password: %d", st)
	}
	if st := change(c, "wrong-pass", "new-password-1", nil); st != 400 {
		t.Fatalf("wrong current password: %d", st)
	}
	if st := change(c, "password1", "short", nil); st != 400 {
		t.Fatalf("short new password: %d", st)
	}
	if st := change(c, "password1", "new-password-1", nil); st != 200 {
		t.Fatalf("change %d %+v", st, out)
	}

	if st := c.json("GET", "/v1/me", nil, nil, &out); st != 200 {
		t.Fatalf("own session signed out: %d", st)
	}
	if st := other.json("GET", "/v1/me", nil, nil, &out); st != 401 {
		t.Fatalf("other session survived: %d", st)
	}
	fresh := newClient(t, ts.URL)
	if st := fresh.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "password1"}, nil, &out); st != 401 {
		t.Fatalf("old password still works: %d", st)
	}
	if st := fresh.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "new-password-1"}, nil, &out); st != 200 {
		t.Fatalf("new password login: %d", st)
	}
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "x 10 bs"}, bearer, &out); st != 201 {
		t.Fatalf("agent token broke after password change: %d", st)
	}
}

func TestHideCategoryAndCloseAccount(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	var acct, empty, group, groc, fun, tok, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Main", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/accounts", map[string]any{"name": "Old", "type": "cash", "currency": "BOB"}, nil, &empty)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Fun", "currency": "BOB"}, nil, &fun)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	grocPath := "/v1/categories/" + itoa(int64(groc["id"].(float64)))
	funPath := "/v1/categories/" + itoa(int64(fun["id"].(float64)))
	acctPath := "/v1/accounts/" + itoa(int64(acct["id"].(float64)))
	emptyPath := "/v1/accounts/" + itoa(int64(empty["id"].(float64)))

	other := newClient(t, ts.URL)
	var u map[string]any
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(int64(u["id"].(float64)))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	if st := other.json("PATCH", grocPath, map[string]any{"hidden": true}, nil, &out); st != 404 {
		t.Fatalf("other user hides my category: %d", st)
	}
	if st := other.json("PATCH", emptyPath, map[string]any{"closed": true}, nil, &out); st != 404 {
		t.Fatalf("other user closes my account: %d", st)
	}

	if st := c.json("PATCH", grocPath, map[string]any{"hidden": true}, nil, &out); st != 200 || out["hidden"] != true || out["name"] != "Groceries" {
		t.Fatalf("hide %d %+v", st, out)
	}
	var draft map[string]any
	c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft)
	if draft["suggested_category_id"] != nil {
		t.Fatalf("hidden category suggested: %+v", draft)
	}
	var res map[string]any
	c.json("POST", "/v1/drafts/"+itoa(int64(draft["id"].(float64)))+"/confirm", map[string]any{"account_id": acct["id"], "category_id": fun["id"], "amount": 5000, "date": "2026-11-10"}, nil, &res)
	if res["overspent"] != true {
		t.Fatalf("confirm should overspend Fun: %+v", res)
	}
	if n := len(res["cover_candidates"].([]any)); n != 0 {
		t.Fatalf("hidden empty category offered as cover: %+v", res["cover_candidates"])
	}
	if st := c.json("PATCH", grocPath, map[string]any{"hidden": false}, nil, &out); st != 200 || out["hidden"] != false {
		t.Fatalf("unhide %d %+v", st, out)
	}
	if st := c.json("PATCH", funPath, map[string]any{"name": "Fun money", "group_id": group["id"]}, nil, &out); st != 200 || out["hidden"] != false {
		t.Fatalf("rename still works %d %+v", st, out)
	}

	if st := c.json("PATCH", acctPath, map[string]any{"closed": true}, nil, &out); st != 400 {
		t.Fatalf("closed an account with money: %d %+v", st, out)
	}
	if st := c.json("PATCH", emptyPath, map[string]any{"closed": true}, nil, &out); st != 200 || out["closed"] != true {
		t.Fatalf("close %d %+v", st, out)
	}
	var accts []map[string]any
	c.json("GET", "/v1/accounts", nil, nil, &accts)
	if accts[0]["closed"] != false || accts[1]["closed"] != true {
		t.Fatalf("accounts after close: %+v", accts)
	}
	if st := c.json("PATCH", emptyPath, map[string]any{"closed": false}, nil, &out); st != 200 || out["closed"] != false {
		t.Fatalf("reopen %d %+v", st, out)
	}
}

type recorder struct {
	choice  string
	offered *[]string
}

func (r recorder) Classify(state string, categories map[string]string) (string, error) {
	*r.offered = (*r.offered)[:0]
	for label := range categories {
		*r.offered = append(*r.offered, label)
	}
	return r.choice, nil
}

func TestSuggestCategory(t *testing.T) {
	var offered []string
	ts := setupClassifier(t, recorder{choice: "Groceries (BOB)", offered: &offered})
	c := loginAdmin(t, ts)
	var g, grocBOB, grocUSD, old, tok, out map[string]any
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &g)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Groceries", "currency": "BOB"}, nil, &grocBOB)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Groceries", "currency": "USD"}, nil, &grocUSD)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Old", "currency": "BOB"}, nil, &old)
	c.json("PATCH", "/v1/categories/"+itoa(int64(old["id"].(float64))), map[string]any{"hidden": true}, nil, &out)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g", "permission": "full"}, nil, &tok)

	other := newClient(t, ts.URL)
	var u, og, theirs map[string]any
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(int64(u["id"].(float64)))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	other.json("POST", "/v1/category-groups", map[string]string{"name": "Theirs"}, nil, &og)
	other.json("POST", "/v1/categories", map[string]any{"group_id": og["id"], "name": "Groceries", "currency": "BOB"}, nil, &theirs)

	if st := c.json("POST", "/v1/suggest", map[string]string{"text": "Hipermaxi", "currency": "BOB"}, nil, &out); st != 200 || out["category_id"] != grocBOB["id"] {
		t.Fatalf("suggest %d %+v want %v", st, out, grocBOB["id"])
	}
	if len(offered) != 1 || offered[0] != "Groceries (BOB)" {
		t.Fatalf("offered %v", offered)
	}
	if st := c.json("POST", "/v1/suggest", map[string]string{"text": "Hipermaxi", "currency": "bob"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &out); st != 200 || out["category_id"] != grocBOB["id"] {
		t.Fatalf("suggest by token %d %+v", st, out)
	}
	if st := c.json("POST", "/v1/suggest", map[string]string{"text": "Hipermaxi", "currency": "USD"}, nil, &out); st != 200 || out["category_id"] != nil {
		t.Fatalf("USD suggest %d %+v", st, out)
	}
	if st := other.json("POST", "/v1/suggest", map[string]string{"text": "Hipermaxi", "currency": "BOB"}, nil, &out); st != 200 || out["category_id"] != theirs["id"] {
		t.Fatalf("other suggest %d %+v want %v", st, out, theirs["id"])
	}
	if st := c.json("POST", "/v1/suggest", map[string]string{"text": "x", "currency": "EUR"}, nil, &out); st != 400 {
		t.Fatalf("bad currency %d", st)
	}
	if st := newClient(t, ts.URL).json("POST", "/v1/suggest", map[string]string{"text": "x", "currency": "BOB"}, nil, &out); st != 401 {
		t.Fatalf("signed out %d", st)
	}
}

func TestSuggestWhenJevIsDown(t *testing.T) {
	ts := setupClassifier(t, jev.Fake{Err: errJevDown})
	c := loginAdmin(t, ts)
	var g, out map[string]any
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &g)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Groceries", "currency": "BOB"}, nil, &out)
	if st := c.json("POST", "/v1/suggest", map[string]string{"text": "Hipermaxi", "currency": "BOB"}, nil, &out); st != 200 || out["category_id"] != nil {
		t.Fatalf("jev down %d %+v", st, out)
	}
}

func TestSuggestAmbiguousNameSuggestsNothing(t *testing.T) {
	var offered []string
	ts := setupClassifier(t, recorder{choice: "Groceries (BOB)", offered: &offered})
	c := loginAdmin(t, ts)
	var g1, g2, out map[string]any
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Home"}, nil, &g1)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Office"}, nil, &g2)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g1["id"], "name": "Groceries", "currency": "BOB"}, nil, &out)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g2["id"], "name": "Groceries", "currency": "BOB"}, nil, &out)
	if st := c.json("POST", "/v1/suggest", map[string]string{"text": "Hipermaxi", "currency": "BOB"}, nil, &out); st != 200 || out["category_id"] != nil {
		t.Fatalf("ambiguous suggest %d %+v", st, out)
	}
	var tok, draft map[string]any
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	c.json("POST", "/v1/notes", map[string]string{"text": "groceries 5 bs"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &draft)
	if draft["suggested_category_id"] != nil {
		t.Fatalf("note got an ambiguous suggestion: %+v", draft)
	}
}

type recordCriteria struct {
	choice   string
	criteria *map[string]string
}

func (r recordCriteria) Classify(state string, categories map[string]string) (string, error) {
	*r.criteria = categories
	return r.choice, nil
}

func TestNoteSuggestsFromHistoryAndReportsEmptyCategory(t *testing.T) {
	var criteria map[string]string
	ts := setupClassifier(t, recordCriteria{choice: "Comida (BOB)", criteria: &criteria})
	c := loginAdmin(t, ts)
	var acct, g, comida, limpieza, tok, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Banco", "type": "checking", "currency": "BOB", "starting_balance": 50000, "date": "2026-01-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Hogar"}, nil, &g)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Comida", "currency": "BOB"}, nil, &comida)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Limpieza", "currency": "BOB"}, nil, &limpieza)
	for _, p := range []struct {
		payee string
		cat   any
	}{{"Amarket", comida["id"]}, {"Hipermaxi", comida["id"]}, {"Amarket", comida["id"]}, {"Sapolio", limpieza["id"]}} {
		c.json("POST", "/v1/transactions", map[string]any{"account_id": acct["id"], "category_id": p.cat, "amount": -100, "date": "2026-01-02", "payee": p.payee}, nil, &out)
	}
	c.json("POST", "/v1/assign", map[string]any{"category_id": comida["id"], "month": "2026-01", "amount": 300}, nil, &out)
	c.json("POST", "/v1/tokens", map[string]string{"name": "puck"}, nil, &tok)
	bearer := map[string]string{"Authorization": "Bearer " + tok["token"].(string)}

	var note map[string]any
	if st := c.json("POST", "/v1/notes", map[string]string{"text": "desayuno con queso y una coca"}, bearer, &note); st != 201 {
		t.Fatalf("note %d %+v", st, note)
	}
	if note["suggested_category_id"] != comida["id"] || note["currency"] != "BOB" || note["parse_error"] != "could not find an amount" {
		t.Fatalf("draft %+v", note)
	}
	if got := criteria["Comida (BOB)"]; !strings.Contains(got, "Past examples: Amarket, Hipermaxi") {
		t.Fatalf("Comida criteria %q", got)
	}
	if got := criteria["Limpieza (BOB)"]; !strings.Contains(got, "Sapolio") || strings.Contains(got, "Amarket") {
		t.Fatalf("Limpieza criteria %q", got)
	}
	cat := note["category"].(map[string]any)
	if cat["available"] != float64(0) || cat["empty"] != true || cat["available_after"] != nil || cat["ready_to_assign"] != float64(49700) {
		t.Fatalf("category %+v", cat)
	}
	if !strings.Contains(cat["notice"].(string), "no money this month") || !strings.Contains(cat["notice"].(string), "497.00 BOB") {
		t.Fatalf("notice %q", cat["notice"])
	}

	c.json("POST", "/v1/assign", map[string]any{"category_id": comida["id"], "month": time.Now().In(laPazTZ()).Format("2006-01"), "amount": 2000}, nil, &out)
	c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 5 bs"}, bearer, &note)
	cat = note["category"].(map[string]any)
	if cat["empty"] != false || cat["available_after"] != float64(1500) || !strings.Contains(cat["notice"].(string), "15.00 BOB available") {
		t.Fatalf("funded category %+v", cat)
	}
	c.json("POST", "/v1/notes", map[string]string{"text": "cena 30 bs"}, bearer, &note)
	cat = note["category"].(map[string]any)
	if cat["empty"] != true || cat["available_after"] != float64(-1000) || !strings.Contains(cat["notice"].(string), "overspends it by 10.00 BOB") {
		t.Fatalf("overspending note %+v", cat)
	}

	var res map[string]any
	c.json("POST", "/v1/drafts/"+itoa(int64(note["id"].(float64)))+"/confirm", map[string]any{"account_id": acct["id"], "category_id": comida["id"], "amount": 3000}, nil, &res)
	if res["overspent"] != true || res["ready_to_assign"] != float64(47700) {
		t.Fatalf("confirm %+v", res)
	}

	c.json("POST", "/v1/notes", map[string]string{"text": "otra cosa"}, bearer, &note)
	if got := criteria["Comida (BOB)"]; !strings.Contains(got, "cena 30 bs") {
		t.Fatalf("confirmed note missing from history: %q", got)
	}

	c.json("POST", "/v1/assign", map[string]any{"category_id": comida["id"], "month": time.Now().In(laPazTZ()).Format("2006-01"), "amount": 2100}, nil, &out)
	c.json("POST", "/v1/drafts/"+itoa(int64(note["id"].(float64)))+"/confirm", map[string]any{"account_id": acct["id"], "category_id": comida["id"], "amount": 100}, nil, &res)
	if res["overspent"] != false || res["ready_to_assign"] != float64(45600) {
		t.Fatalf("funded confirm %+v", res)
	}

	c.json("POST", "/v1/notes", map[string]string{"text": "pan 10 bs"}, bearer, &note)
	cat = note["category"].(map[string]any)
	if cat["available_after"] != float64(0) || cat["empty"] != true || !strings.Contains(cat["notice"].(string), "uses the last of it") {
		t.Fatalf("exact-zero note %+v", cat)
	}
}

func TestNoteKeepsExplicitCurrencyWithBadAmount(t *testing.T) {
	var offered []string
	ts := setupClassifier(t, recorder{choice: "Groceries (BOB)", offered: &offered})
	c := loginAdmin(t, ts)
	var g, tok, out, note map[string]any
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Needs"}, nil, &g)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Groceries", "currency": "BOB"}, nil, &out)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Snacks", "currency": "USD"}, nil, &out)
	c.json("POST", "/v1/tokens", map[string]string{"name": "g"}, nil, &tok)
	c.json("POST", "/v1/notes", map[string]string{"text": "Groceries 0 USD"}, map[string]string{"Authorization": "Bearer " + tok["token"].(string)}, &note)
	if note["currency"] != "USD" || note["suggested_category_id"] != nil || note["parse_error"] != "amount must be positive" {
		t.Fatalf("draft %+v", note)
	}
	if len(offered) != 1 || offered[0] != "Snacks (USD)" {
		t.Fatalf("offered %v", offered)
	}
}

func TestMCP(t *testing.T) {
	ts := setupClassifier(t, jev.Fake{Choice: "Groceries (BOB)"})
	c := loginAdmin(t, ts)
	var acct, g, groc, fun, old, snacks, tok, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Banco", "type": "checking", "currency": "BOB", "starting_balance": 10000, "date": "2026-01-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Hogar"}, nil, &g)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Groceries", "currency": "BOB"}, nil, &groc)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Fun", "currency": "BOB"}, nil, &fun)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Old", "currency": "BOB"}, nil, &old)
	c.json("POST", "/v1/categories", map[string]any{"group_id": g["id"], "name": "Snacks", "currency": "USD"}, nil, &snacks)
	c.json("PATCH", "/v1/categories/"+itoa(int64(old["id"].(float64))), map[string]any{"hidden": true}, nil, &out)
	c.json("POST", "/v1/assign", map[string]any{"category_id": fun["id"], "month": time.Now().In(laPazTZ()).Format("2006-01"), "amount": 2000}, nil, &out)
	c.json("POST", "/v1/tokens", map[string]string{"name": "puck"}, nil, &tok)
	bearer := map[string]string{"Authorization": "Bearer " + tok["token"].(string)}

	call := func(cl *client, h map[string]string, method string, params any) map[string]any {
		t.Helper()
		var res map[string]any
		if st := cl.json("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}, h, &res); st != 200 {
			t.Fatalf("%s: %d %+v", method, st, res)
		}
		return res
	}
	tool := func(cl *client, h map[string]string, name string, args any) (string, map[string]any) {
		t.Helper()
		res := call(cl, h, "tools/call", map[string]any{"name": name, "arguments": args})["result"].(map[string]any)
		text := res["content"].([]any)[0].(map[string]any)["text"].(string)
		if res["isError"] == true {
			return text, nil
		}
		return text, res["structuredContent"].(map[string]any)
	}

	if st := c.json("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, nil, nil); st != 401 {
		t.Fatalf("cookie on /mcp: %d", st)
	}
	if st := newClient(t, ts.URL).json("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, nil, nil); st != 401 {
		t.Fatalf("no token on /mcp: %d", st)
	}
	if st := c.json("GET", "/mcp", nil, bearer, nil); st != 405 {
		t.Fatalf("GET /mcp: %d", st)
	}

	init := call(c, bearer, "initialize", map[string]any{"protocolVersion": "2025-06-18"})["result"].(map[string]any)
	if init["protocolVersion"] != "2025-06-18" || init["capabilities"].(map[string]any)["tools"] == nil {
		t.Fatalf("initialize %+v", init)
	}
	if v := call(c, bearer, "initialize", map[string]any{"protocolVersion": "1999-01-01"})["result"].(map[string]any)["protocolVersion"]; v != []string{"2025-11-25", "2025-06-18", "2025-03-26"}[0] {
		t.Fatalf("unsupported version answered %v", v)
	}
	if st := c.json("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}, bearer, nil); st != 202 {
		t.Fatalf("notification: %d", st)
	}
	if e := call(c, bearer, "resources/list", nil)["error"].(map[string]any); e["code"] != float64(-32601) {
		t.Fatalf("unknown method %+v", e)
	}
	var names []string
	for _, raw := range call(c, bearer, "tools/list", nil)["result"].(map[string]any)["tools"].([]any) {
		names = append(names, raw.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "add_note,list_categories,ready_to_assign" {
		t.Fatalf("tools %v", names)
	}

	text, note := tool(c, bearer, "add_note", map[string]any{"text": "mercado 25 bs"})
	if note["suggested_category_id"] != groc["id"] || note["amount"] != float64(2500) || note["status"] != "pending" {
		t.Fatalf("add_note %+v", note)
	}
	if !strings.Contains(text, "Draft saved under Groceries") || !strings.Contains(text, "no money this month") || !strings.Contains(text, "80.00 BOB") {
		t.Fatalf("add_note text %q", text)
	}
	var drafts []map[string]any
	c.json("GET", "/v1/drafts", nil, nil, &drafts)
	if len(drafts) != 1 || drafts[0]["id"] != note["id"] {
		t.Fatalf("drafts %+v", drafts)
	}
	if text, data := tool(c, bearer, "add_note", map[string]any{"text": " "}); data != nil || text != "text is required" {
		t.Fatalf("empty note %q %+v", text, data)
	}
	if _, data := tool(c, bearer, "add_note", map[string]any{"txt": "typo"}); data != nil {
		t.Fatalf("unknown argument accepted %+v", data)
	}

	catNames := func(data map[string]any) string {
		var ns []string
		for _, raw := range data["categories"].([]any) {
			ns = append(ns, raw.(map[string]any)["name"].(string))
		}
		return strings.Join(ns, ",")
	}
	text, data := tool(c, bearer, "list_categories", map[string]any{"empty_only": true})
	if catNames(data) != "Groceries,Snacks" || !strings.Contains(text, "Hogar / Groceries: 0.00 BOB available (empty)") {
		t.Fatalf("empty categories %q %+v", text, data)
	}
	if _, data := tool(c, bearer, "list_categories", map[string]any{"currency": "BOB"}); catNames(data) != "Groceries,Fun" {
		t.Fatalf("BOB categories %+v", data)
	}

	text, _ = tool(c, bearer, "ready_to_assign", nil)
	var plan map[string]any
	c.json("GET", "/v1/plan?month="+time.Now().In(laPazTZ()).Format("2006-01"), nil, nil, &plan)
	if text != "Ready to Assign: 80.00 BOB, 0.00 USD." || rtaOf(plan, "BOB") != 8000 {
		t.Fatalf("ready_to_assign %q, plan %d", text, rtaOf(plan, "BOB"))
	}

	other := newClient(t, ts.URL)
	var u, otok map[string]any
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(int64(u["id"].(float64)))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	other.json("POST", "/v1/tokens", map[string]string{"name": "o"}, nil, &otok)
	obearer := map[string]string{"Authorization": "Bearer " + otok["token"].(string)}
	if text, data := tool(other, obearer, "list_categories", nil); len(data["categories"].([]any)) != 0 || text != time.Now().In(laPazTZ()).Format("2006-01")+"\nNo categories match." {
		t.Fatalf("other user's categories %q %+v", text, data)
	}
	if text, _ := tool(other, obearer, "ready_to_assign", nil); text != "Ready to Assign: 0.00 BOB, 0.00 USD." {
		t.Fatalf("other user's RTA %q", text)
	}
	if _, data := tool(other, obearer, "add_note", map[string]any{"text": "x 5 bs"}); data["suggested_category_id"] != nil || data["category"] != nil {
		t.Fatalf("other user's note used my categories %+v", data)
	}
}

func laPazTZ() *time.Location {
	loc, err := time.LoadLocation("America/La_Paz")
	if err != nil {
		return time.FixedZone("America/La_Paz", -4*3600)
	}
	return loc
}

func TestAgentEditsAndDeletesATransaction(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	id := func(m map[string]any) int64 { return int64(m["id"].(float64)) }
	var main, wallet, dollars, group, food, fun, tok, spend, income, u map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Main", "type": "checking", "currency": "BOB", "starting_balance": 100000, "date": "2026-11-01"}, nil, &main)
	c.json("POST", "/v1/accounts", map[string]any{"name": "Wallet", "type": "cash", "currency": "BOB", "starting_balance": 20000, "date": "2026-11-01"}, nil, &wallet)
	c.json("POST", "/v1/accounts", map[string]any{"name": "Dollars", "type": "savings", "currency": "USD", "starting_balance": 5000, "date": "2026-11-01"}, nil, &dollars)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Everyday"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Food", "currency": "BOB"}, nil, &food)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Fun", "currency": "BOB"}, nil, &fun)
	c.json("POST", "/v1/tokens", map[string]string{"name": "operator", "permission": "full"}, nil, &tok)
	bearer := map[string]string{"Authorization": "Bearer " + tok["token"].(string)}
	c.json("POST", "/v1/transactions", map[string]any{"account_id": main["id"], "category_id": food["id"], "amount": -4000, "date": "2026-11-05", "payee": "Lunch", "memo": "team"}, bearer, &spend)
	c.json("POST", "/v1/transactions", map[string]any{"account_id": main["id"], "category_id": fun["id"], "amount": 700, "date": "2026-11-06", "payee": "Refund"}, bearer, &income)
	path := "/v1/transactions/" + itoa(id(spend))

	check := func(step string, mainWant, walletWant, foodWant, funWant int64) {
		t.Helper()
		var accts []map[string]any
		c.json("GET", "/v1/accounts", nil, nil, &accts)
		for _, a := range accts {
			want := map[any]int64{"Main": mainWant, "Wallet": walletWant, "Dollars": 5000}[a["name"]]
			if got := int64(a["balance"].(float64)); got != want {
				t.Errorf("%s: %s balance %d, want %d", step, a["name"], got, want)
			}
		}
		var plan map[string]any
		c.json("GET", "/v1/plan?month=2026-11", nil, nil, &plan)
		if f, g := catAvail(plan, "Food"), catAvail(plan, "Fun"); f != foodWant || g != funWant {
			t.Errorf("%s: Food %d Fun %d, want %d and %d", step, f, g, foodWant, funWant)
		}
	}
	check("before", 96700, 20000, -4000, 700)

	var out map[string]any
	if st := c.json("PATCH", path, map[string]any{"amount": -4500}, bearer, &out); st != 200 {
		t.Fatalf("edit amount %d %+v", st, out)
	}
	if out["amount"] != float64(-4500) || out["payee"] != "Lunch" || out["memo"] != "team" || out["date"] != "2026-11-05" || out["category_id"] != food["id"] || out["account_id"] != main["id"] || out["kind"] != "outflow" || out["currency"] != "BOB" {
		t.Fatalf("editing the amount changed other fields: %+v", out)
	}
	check("amount", 96200, 20000, -4500, 700)

	if st := c.json("PATCH", path, map[string]any{"account_id": wallet["id"], "category_id": fun["id"], "memo": "", "id": 999, "currency": "USD"}, bearer, &out); st != 200 || out["id"] != spend["id"] || out["currency"] != "BOB" || out["memo"] != "" {
		t.Fatalf("move %d %+v", st, out)
	}
	check("move", 100700, 15500, 0, -3800)

	var cleared map[string]any
	if st := c.json("PATCH", "/v1/transactions/"+itoa(id(income)), map[string]any{"category_id": nil}, bearer, &cleared); st != 200 || cleared["category_id"] != nil {
		t.Fatalf("clear an inflow's category %d %+v", st, cleared)
	}
	check("clear category", 100700, 15500, 0, -4500)

	for name, body := range map[string]map[string]any{
		"USD account":              {"account_id": dollars["id"]},
		"outflow without category": {"category_id": nil},
		"bad date":                 {"date": "05/11/2026"},
		"fractional amount":        {"amount": 1.5},
	} {
		if st := c.json("PATCH", path, body, bearer, &out); st != 400 {
			t.Errorf("%s: %d, want 400", name, st)
		}
	}

	other := newClient(t, ts.URL)
	other.json("POST", "/v1/auth/register", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u)
	c.json("POST", "/v1/admin/users/"+itoa(id(u))+"/approve", map[string]any{}, nil, &u)
	other.json("POST", "/v1/auth/login", map[string]string{"email": "o@example.com", "password": "password1"}, nil, &u)
	if st := other.json("PATCH", path, map[string]any{"amount": -1}, nil, nil); st != 404 {
		t.Errorf("another user's edit: %d, want 404", st)
	}
	if st := other.json("DELETE", path, nil, nil, nil); st != 404 {
		t.Errorf("another user's delete: %d, want 404", st)
	}
	check("rejected edits", 100700, 15500, 0, -4500)

	c.json("POST", "/v1/transfers", map[string]any{"from_account_id": main["id"], "to_account_id": wallet["id"], "amount": 1000, "date": "2026-11-08"}, bearer, nil)
	var rows []map[string]any
	c.json("GET", "/v1/accounts/"+itoa(id(main))+"/transactions", nil, bearer, &rows)
	transfer := "/v1/transactions/" + itoa(id(rows[len(rows)-1]))
	if st := c.json("PATCH", transfer, map[string]any{"amount": -1}, bearer, nil); st != 400 {
		t.Errorf("edit a transfer: %d, want 400", st)
	}
	if st := c.json("DELETE", transfer, nil, bearer, nil); st != 400 {
		t.Errorf("delete a transfer: %d, want 400", st)
	}
	check("transfer", 99700, 16500, 0, -4500)

	if st := c.json("DELETE", path, nil, bearer, nil); st != 204 {
		t.Fatalf("delete %d", st)
	}
	check("delete", 99700, 21000, 0, 0)
	if st := c.json("DELETE", path, nil, bearer, nil); st != 404 {
		t.Errorf("delete twice: %d, want 404", st)
	}
}
