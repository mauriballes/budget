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
	if st := admin.json("POST", "/v1/tokens", map[string]string{"name": "puck"}, nil, &tok); st != 201 {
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
