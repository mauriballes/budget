package feature_test

import (
	"app/commands"
	"app/internal/jev"
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestBearerAndCookieBoundaries(t *testing.T) {
	ts := setup(t)
	admin := loginAdmin(t, ts)
	var u map[string]any

	other := newClient(t, ts.URL)
	other.json("POST", "/v1/auth/register", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u)
	otherID := int64(u["id"].(float64))
	admin.json("POST", "/v1/admin/users/"+itoa(otherID)+"/approve", map[string]any{}, nil, &u)
	if st := other.json("POST", "/v1/auth/login", map[string]string{"email": "other@example.com", "password": "password1"}, nil, &u); st != 200 {
		t.Fatalf("other login %d", st)
	}

	var tok map[string]any
	if st := admin.json("POST", "/v1/tokens", map[string]string{"name": "puck", "permission": "full"}, nil, &tok); st != 201 {
		t.Fatalf("token %d", st)
	}
	bearer := map[string]string{"Authorization": "Bearer " + tok["token"].(string)}
	wrong := map[string]string{"Authorization": "Bearer bgt_not_a_token"}

	if st := other.json("GET", "/v1/me", nil, bearer, &u); st != 200 || u["email"] != "admin@example.com" {
		t.Fatalf("bearer with another user's cookie: %d %v, want the token's user", st, u["email"])
	}
	if st := other.json("GET", "/v1/me", nil, wrong, &u); st != 401 {
		t.Fatalf("bad bearer with a valid cookie: %d, want 401 and no cookie fallback", st)
	}
	if st := other.json("POST", "/v1/notes", map[string]string{"text": "x 10 bs"}, nil, &u); st != 401 {
		t.Fatalf("notes door with only a session cookie: %d, want 401", st)
	}
	if st := other.json("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, nil, &u); st != 401 {
		t.Fatalf("mcp with only a session cookie: %d, want 401", st)
	}

	fresh := newClient(t, ts.URL)
	if st := fresh.json("POST", "/v1/categories", map[string]any{}, bearer, &u); st == 419 || st == 401 {
		t.Fatalf("bearer write without CSRF token: %d", st)
	}

	resp := other.do(http.MethodPost, "/v1/category-groups", map[string]string{"name": "x"}, map[string]string{"X-XSRF-TOKEN": "forged"})
	resp.Body.Close()
	if resp.StatusCode != 419 {
		t.Fatalf("cookie write with a forged CSRF token: %d, want 419", resp.StatusCode)
	}

	var toks []map[string]any
	admin.json("GET", "/v1/tokens", nil, nil, &toks)
	if st := admin.json("DELETE", "/v1/tokens/"+itoa(int64(toks[0]["id"].(float64))), nil, nil, nil); st != 204 {
		t.Fatalf("revoke %d", st)
	}
	if st := fresh.json("GET", "/v1/me", nil, bearer, &u); st != 401 {
		t.Fatalf("revoked token: %d, want 401", st)
	}

	admin.json("POST", "/v1/admin/users/"+itoa(otherID)+"/reject", map[string]any{}, nil, &u)
	if st := other.json("GET", "/v1/me", nil, nil, &u); st != 401 {
		t.Fatalf("rejected user's session still works: %d", st)
	}
}

func TestResetPasswordSignsOutEverySession(t *testing.T) {
	ts, app := setupApp(t, jev.Fake{})
	c := loginAdmin(t, ts)
	var u map[string]any
	if st := c.json("GET", "/v1/me", nil, nil, &u); st != 200 {
		t.Fatalf("me before reset %d", st)
	}
	if err := commands.ResetPasswordFrom(app.Context(context.Background()), "admin@example.com", strings.NewReader("brand-new-pass\n")); err != nil {
		t.Fatal(err)
	}
	if st := c.json("GET", "/v1/me", nil, nil, &u); st != 401 {
		t.Fatalf("session after reset-password: %d, want 401", st)
	}
	fresh := newClient(t, ts.URL)
	if st := fresh.json("POST", "/v1/auth/login", map[string]string{"email": "admin@example.com", "password": "brand-new-pass"}, nil, &u); st != 200 {
		t.Fatalf("login with the new password %d", st)
	}
}

func TestTokenPermissions(t *testing.T) {
	ts := setup(t)
	admin := loginAdmin(t, ts)
	agent := newClient(t, ts.URL)
	bearers := map[string]map[string]string{}
	for sent, want := range map[string]string{"": "notes", "notes": "notes", "full": "full"} {
		body := map[string]string{"name": "agent-" + sent}
		if sent != "" {
			body["permission"] = sent
		}
		var tok map[string]any
		if st := admin.json("POST", "/v1/tokens", body, nil, &tok); st != 201 || tok["permission"] != want {
			t.Fatalf("token with permission %q: %d %v, want %s", sent, st, tok["permission"], want)
		}
		bearers[sent] = map[string]string{"Authorization": "Bearer " + tok["token"].(string)}
	}
	var toks []map[string]any
	if st := admin.json("POST", "/v1/tokens", map[string]string{"name": "x", "permission": "admin"}, nil, nil); st != 400 {
		t.Fatalf("unknown permission: %d, want 400", st)
	}
	admin.json("GET", "/v1/tokens", nil, nil, &toks)
	if len(toks) != 3 {
		t.Fatalf("tokens after a rejected create: %+v", toks)
	}
	for _, tok := range toks {
		want := "notes"
		if tok["name"] == "agent-full" {
			want = "full"
		}
		if tok["permission"] != want {
			t.Fatalf("listed %v with permission %v, want %s", tok["name"], tok["permission"], want)
		}
	}

	status := func(method, path, permission string) int {
		var body any
		if method != http.MethodGet && method != http.MethodDelete {
			body = map[string]any{}
		}
		return agent.json(method, path, body, bearers[permission], nil)
	}
	for _, route := range []string{
		"GET /v1/accounts", "POST /v1/accounts", "PATCH /v1/accounts/999", "GET /v1/accounts/999/transactions",
		"POST /v1/accounts/999/reconcile", "POST /v1/transactions", "PATCH /v1/transactions/999", "DELETE /v1/transactions/999",
		"POST /v1/transfers", "GET /v1/categories", "POST /v1/category-groups", "PATCH /v1/category-groups/999",
		"POST /v1/categories", "PATCH /v1/categories/999", "POST /v1/assign", "POST /v1/cover", "GET /v1/plan",
		"POST /v1/suggest", "GET /v1/drafts", "POST /v1/drafts/999/confirm", "DELETE /v1/drafts/999",
	} {
		method, path, _ := strings.Cut(route, " ")
		for _, permission := range []string{"", "notes"} {
			if st := status(method, path, permission); st != 403 {
				t.Errorf("%s with a notes token (sent %q): %d, want 403", route, permission, st)
			}
		}
		if st := status(method, path, "full"); st == 401 || st == 403 || st == 405 || st == 419 {
			t.Errorf("%s with a full token: %d", route, st)
		}
	}
	for _, route := range []string{
		"POST /v1/me/password", "GET /v1/tokens", "POST /v1/tokens", "DELETE /v1/tokens/" + itoa(int64(toks[0]["id"].(float64))),
		"GET /v1/admin/users", "POST /v1/admin/users/1/approve", "POST /v1/admin/users/1/reject",
	} {
		method, path, _ := strings.Cut(route, " ")
		for _, permission := range []string{"notes", "full"} {
			if st := status(method, path, permission); st != 403 {
				t.Errorf("%s with an admin's %s token: %d, want 403", route, permission, st)
			}
		}
	}
	for _, permission := range []string{"notes", "full"} {
		if st := agent.json("POST", "/v1/notes", map[string]string{"text": "x 10 bs"}, bearers[permission], nil); st != 201 {
			t.Errorf("note with a %s token: %d", permission, st)
		}
		if st := agent.json("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, bearers[permission], nil); st != 200 {
			t.Errorf("mcp with a %s token: %d", permission, st)
		}
		if st := status("GET", "/v1/me", permission); st != 200 {
			t.Errorf("me with a %s token: %d", permission, st)
		}
	}
	admin.json("GET", "/v1/tokens", nil, nil, &toks)
	if len(toks) != 3 {
		t.Fatalf("an agent token changed the token list: %+v", toks)
	}
}
