---
name: adding-an-endpoint
description: Adds a /v1 HTTP endpoint to the budget app end to end (ledger function, handler in handlers/api, route, feature test). Use when the UI or an agent needs a new API route or a change to one.
---

# Adding an endpoint

Copy `POST /v1/cover` as the worked example. It touches every layer:

| Layer | File | What to write |
|---|---|---|
| Ledger | `internal/ledger/categories.go` (`Cover`) | Function taking `ctx context.Context, budgetID int64` first. Validate input, check ownership through a `Get*(ctx, budgetID, id)` call, query with `db.From(ctx)`, and wrap multi-row writes in `db.Transaction(ctx, func(ctx context.Context) error {…})`, using only the inner `ctx`. |
| Handler | `handlers/api/categories.go` (`Cover`) | Decode the body with `Bind[struct{…}](r)`, call the ledger with `r` as the context and `budgetID(r)`, return through `JSON` / `Fail`. |
| Route | `routes/web.go` | Inside the `/v1` group: `route.Post("/...", api.Handler)` under `middleware.APIUser{TokenPermission: authstore.PermissionFull}` for the ledger, or under `middleware.SessionOnly{}` when no agent token may call it (tokens, password, and `middleware.Admin{}` routes). Agent-only doors go in `routes/agents.go` behind `middleware.AgentToken{}`. |
| Test | `tests/feature/api_test.go` (`TestCoverEndpoint`) | Success with exact numbers, every rejection, and another user's ids. |

Put each handler in the file for its resource (accounts, categories, drafts, sessions, tokens). Make a new file only for a new resource. If a page needs the same write, add a web route and an Inertia handler too (see the `adding-a-page` skill); the browser UI does not call `/v1`, except for payee suggestions in `resources/js/lib/suggest.ts`.

## Rules that a test must prove

- Another user's id behaves like a missing row (404). Test it with a second approved user, as `TestCoverEndpoint` does.
- Same currency only for anything that moves money between categories or accounts.
- Amounts are `int64` minor units. Reject `<= 0` where a direction is implied.
- A rejected request changes nothing. Assert the plan or balance after each rejection.
- Errors: `ledger.ErrNotFound` → 404, `ErrConflict` → 409, any other error → 400 with its message (see `Fail` in `handlers/api/respond.go`).

Check that the test catches bugs: remove each guard once, confirm the test fails, then restore it.

## Finish

```bash
go vet ./... && go test ./...
```

Keep existing response shapes stable; agents depend on them, and `handlers/api` encodes with `encoding/json` so the bytes do not change. If e2e setup uses the endpoint, extend the matching journey (see the `running-e2e` skill).
