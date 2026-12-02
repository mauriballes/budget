package feature_test

import "testing"

func TestAConfirmThatFailsWritesNothing(t *testing.T) {
	ts := setup(t)
	c := loginAdmin(t, ts)
	bearer := map[string]string{}
	var acct, group, food, usdFun, tok, draft, out map[string]any
	c.json("POST", "/v1/accounts", map[string]any{"name": "Wallet", "type": "cash", "currency": "BOB", "starting_balance": 10000, "date": "2026-11-01"}, nil, &acct)
	c.json("POST", "/v1/category-groups", map[string]string{"name": "Everyday"}, nil, &group)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Food", "currency": "BOB"}, nil, &food)
	c.json("POST", "/v1/categories", map[string]any{"group_id": group["id"], "name": "Fun", "currency": "USD"}, nil, &usdFun)
	c.json("POST", "/v1/tokens", map[string]string{"name": "t"}, nil, &tok)
	bearer["Authorization"] = "Bearer " + tok["token"].(string)
	c.json("POST", "/v1/notes", map[string]string{"text": "almuerzo 50 bs"}, bearer, &draft)
	path := "/v1/drafts/" + itoa(int64(draft["id"].(float64))) + "/confirm"

	cases := map[string]map[string]any{
		"cover from another currency": {"account_id": acct["id"], "category_id": food["id"], "amount": 5000, "date": "2026-11-05", "cover_from_category_id": usdFun["id"]},
		"date that is not a date":      {"account_id": acct["id"], "category_id": food["id"], "amount": 5000, "date": "soon"},
	}
	for name, body := range cases {
		if st := c.json("POST", path, body, nil, &out); st != 400 {
			t.Fatalf("%s: confirm %d %v, want 400", name, st, out)
		}
		var txns []map[string]any
		c.json("GET", "/v1/accounts/"+itoa(int64(acct["id"].(float64)))+"/transactions", nil, nil, &txns)
		if len(txns) != 1 {
			t.Fatalf("%s: a failed confirm left %d transactions, want only the starting balance", name, len(txns))
		}
		var drafts []map[string]any
		c.json("GET", "/v1/drafts", nil, nil, &drafts)
		if len(drafts) != 1 {
			t.Fatalf("%s: the draft left the inbox after a failed confirm", name)
		}
	}

	ok := map[string]any{"account_id": acct["id"], "category_id": food["id"], "amount": 5000, "date": "2026-11-05"}
	if st := c.json("POST", path, ok, nil, &out); st != 200 {
		t.Fatalf("confirm %d %v", st, out)
	}
	if st := c.json("POST", path, ok, nil, &out); st != 409 {
		t.Fatalf("second confirm %d, want 409", st)
	}
}
