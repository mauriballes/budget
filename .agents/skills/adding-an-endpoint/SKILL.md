---
name: adding-an-endpoint
description: Adds a /v1 HTTP endpoint to the budget app end to end (ledger method, handler, route, Go integration test, typed web client). Use when the UI or an agent needs a new API route or a change to one.
---

# Adding an endpoint

Copy `POST /v1/cover` as the worked example. It touches every layer:

| Layer | File | What to write |
|---|---|---|
| Ledger | `internal/ledger/categories.go` (`Cover`) | Method on `Store`, `userID` first. Validate input, check ownership through a `Get*(userID, id)` call, and wrap multi-row writes in one `s.DB.Begin()` transaction. |
| Handler | `internal/httpapi/categories.go` (`cover`) | Decode a body struct with `readJSON`, call the ledger, return through `writeJSON` / `writeErr`. |
| Route | `internal/httpapi/server.go` | `mux.HandleFunc("POST /v1/...", s.requireUser(s.handler))`. Use `requireAdmin` for admin routes and `requireAgent` only for the notes door. |
| Test | `internal/httpapi/server_test.go` (`TestCoverEndpoint`) | Success with exact numbers, every rejection, and another user's ids. |
| Client | `web/src/lib/api/<resource>.ts` + `types.ts` | One exported function per route, typed request and response. |

Put each file in the one for its resource (accounts, categories, drafts, plan, tokens, auth_handlers). Make a new file only for a new resource.

## Rules that a test must prove

- Another user's id behaves like a missing row (404). Test it with a second approved user, as `TestCoverEndpoint` does.
- Same currency only for anything that moves money between categories or accounts.
- Amounts are `int64` minor units. Reject `<= 0` where a direction is implied.
- A rejected request changes nothing. Assert the plan or balance after each rejection.
- Errors: `ledger.ErrNotFound` → 404, `ErrConflict` → 409, any other error → 400 with its message (see `writeErr`).

Check that the test catches bugs: remove each guard once, confirm the test fails, then restore it.

## Finish

```bash
go vet ./... && go test ./...
cd web && npm run check
```

Keep existing response shapes stable; agents and the UI both depend on them. If the UI uses the endpoint, extend the matching e2e journey (see the `running-e2e` skill).
