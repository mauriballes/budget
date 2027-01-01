package feature_test

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/internal/auth"
	"app/internal/ledger"
	"app/services"
)

type sentEvent struct {
	Event      string         `json:"event"`
	DistinctID string         `json:"distinct_id"`
	Properties map[string]any `json:"properties"`
}

func TestPostHogGetsEventsAndServerErrorsWithoutPersonalData(t *testing.T) {
	var mu sync.Mutex
	var sent []sentEvent
	var raw strings.Builder
	posthog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := io.Reader(r.Body)
		if r.Header.Get("Content-Encoding") == "gzip" {
			body, _ = gzip.NewReader(r.Body)
		}
		data, _ := io.ReadAll(body)
		var batch struct {
			Batch []sentEvent `json:"batch"`
		}
		_ = json.Unmarshal(data, &batch)
		mu.Lock()
		defer mu.Unlock()
		raw.Write(data)
		sent = append(sent, batch.Batch...)
		_, _ = w.Write([]byte(`{"results":{}}`))
	}))
	defer posthog.Close()
	defer services.ClosePostHog()

	ts, app := startApp(t, map[string]string{
		"ADMIN_EMAIL":           "admin@example.com",
		"POSTHOG_PROJECT_TOKEN": "phc_test",
		"POSTHOG_HOST":          posthog.URL,
	}, services.New)
	ctx := app.Context(context.Background())
	admin, err := auth.ByEmail(ctx, "admin@example.com")
	if err != nil {
		t.Fatal(err)
	}

	c := loginAdmin(t, ts)
	post := func(path string, body any, dest any) {
		t.Helper()
		if status := c.json("POST", path, body, nil, dest); status >= 300 {
			t.Fatalf("POST %s: %d", path, status)
		}
	}
	var wallet, bank, group, food, fun struct{ ID int64 }
	post("/v1/accounts", map[string]any{"name": "Secret wallet", "type": "cash", "currency": "BOB", "starting_balance": 7654321, "date": "2027-01-01"}, &wallet)
	post("/v1/accounts", map[string]any{"name": "Secret bank", "type": "checking", "currency": "BOB", "starting_balance": 0, "date": "2027-01-01"}, &bank)
	post("/v1/category-groups", map[string]any{"name": "Secret group"}, &group)
	post("/v1/categories", map[string]any{"group_id": group.ID, "name": "Secret food", "currency": "BOB"}, &food)
	post("/v1/categories", map[string]any{"group_id": group.ID, "name": "Secret fun", "currency": "BOB"}, &fun)
	post("/v1/assign", map[string]any{"category_id": food.ID, "month": "2027-01", "amount": 7654300}, nil)
	post("/v1/cover", map[string]any{"from_category_id": food.ID, "to_category_id": fun.ID, "month": "2027-01", "amount": 7654200}, nil)
	post("/v1/transactions", map[string]any{"account_id": wallet.ID, "category_id": food.ID, "amount": -7654100, "date": "2027-01-01", "payee": "Secret payee"}, nil)
	post("/v1/transfers", map[string]any{"from_account_id": wallet.ID, "to_account_id": bank.ID, "amount": 7654000, "date": "2027-01-01", "memo": "Secret memo"}, nil)

	budgets, err := ledger.ListBudgets(ctx, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	token, err := ledger.Invite(ctx, admin.ID, budgets[0].ID, "guest@example.com", "view", true)
	if err != nil {
		t.Fatal(err)
	}
	newClient(t, ts.URL).json("POST", "/join/"+token, map[string]string{"password": "password1"}, nil, nil)
	guest, err := auth.ByEmail(ctx, "guest@example.com")
	if err != nil {
		t.Fatal(err)
	}
	post("/v1/admin/users/"+strconv.FormatInt(guest.ID, 10)+"/approve", nil, nil)

	laravel.Report(ctx, errors.New("the hourly task failed"))
	if _, err := db.From(ctx).ExecContext(ctx, `ALTER TABLE accounts RENAME TO broken`); err != nil {
		t.Fatal(err)
	}
	resp := c.do("GET", "/accounts", nil, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("the broken page answered %d", resp.StatusCode)
	}

	services.ClosePostHog()
	mu.Lock()
	defer mu.Unlock()
	adminID, guestID := strconv.FormatInt(admin.ID, 10), strconv.FormatInt(guest.ID, 10)
	for _, want := range []struct {
		event, distinctID, property string
		value                       any
	}{
		{"user_logged_in", adminID, "source", "api"},
		{"account_created", adminID, "source", "api"},
		{"budget_assigned", adminID, "source", "api"},
		{"category_covered", adminID, "source", "api"},
		{"transaction_created", adminID, "source", "api"},
		{"transfer_created", adminID, "source", "api"},
		{"user_registered", guestID, "status", "pending"},
		{"invitation_accepted", guestID, "budget_id", float64(budgets[0].ID)},
		{"user_status_changed", adminID, "changed_user_id", float64(guest.ID)},
		{"$exception", adminID, "$exception_level", "error"},
		{"$exception", "server", "$exception_level", "error"},
	} {
		found := false
		for _, e := range sent {
			found = found || e.Event == want.event && e.DistinctID == want.distinctID && e.Properties[want.property] == want.value
		}
		if !found {
			t.Errorf("no %s from %s with %s = %v", want.event, want.distinctID, want.property, want.value)
		}
	}
	for _, private := range []string{"admin@example.com", "guest@example.com", "Secret", "7654321", "7654300", "7654200", "7654100", "7654000"} {
		if strings.Contains(raw.String(), private) {
			t.Errorf("PostHog received %q", private)
		}
	}
}
