# Budget

YNAB-style envelope budgeting in BOB and USD for a few approved users. Agents post spending notes, Jev (TypeSafe) suggests a category, and the user confirms each draft in the web UI. One Laravel Go binary with SQLite, serving Inertia + Svelte pages.

## Where to look

- Why the code is the way it is: `docs/adr/`. ADRs and this file win over `docs/superpowers/`, whose specs and plans record what was decided at the time. The original spec still rules out shared and multiple budgets, which now exist.
- Env vars, deploy, backups, and YNAB import: `docs/development.md`. Env defaults: `bootstrap/app.go` and `services/services.go`.
- UI code: `resources/js/AGENTS.md`. Look and wording: `DESIGN.md`.
- Laravel Go is a beta framework, so check its docs before using an API this repo doesn't use yet: `$(go env GOMODCACHE)/go.laravel.com@v0.1.0/docs`.
- `handlers/api` holds the `/v1` handlers and `handlers/mcp` the MCP endpoint; the other `handlers/<resource>` packages serve the web UI. `actions/` holds the note intake that `/v1/notes` and MCP share.

## Commands

```bash
go vet ./... && go test ./...   # CI does not run vet
npm run check                   # svelte-check
npm run lint:comments
npm run test:e2e                # builds first; stop the Vite dev service before running it
amp orb services ensure         # dev app in an orb; sign in as admin@example.com, password1
```

## Rules

Breaking one is a bug even if tests pass.

- **Money is `int64` minor units plus a currency.** Never floats, in Go or JSON. `4000` with `BOB` means 40.00 Bs.
- **BOB and USD never mix.** Assign, cover, and transfers are same-currency only, Ready to Assign is computed per currency, and there is no FX.
- **Every ledger query is scoped by `budget_id`.** Ledger functions take `ctx`, then `budgetID`, which handlers get from `pages.BudgetID(r)` or `budgetID(r)`. Only `budgets.go`, `sharing.go`, and `trash.go` in `internal/ledger` take `userID`, to decide which budgets a user may open. An id from another budget or user behaves like a missing row, and a new route's test proves it (`docs/adr/0010-multiple-budgets.md`).
- **View access never writes.** A new route that writes to a budget's contents goes behind `EditBudget` (web) or `APIEditBudget` (`/v1`), and into `TestAViewerReadsEverythingAndWritesNothing` (`docs/adr/0011-sharing-budgets.md`).
- **Agents never post to the ledger without the user's confirm.** Notes create drafts, and Jev and the MCP tools never write the ledger. Only a `full` token can, through `/v1`, and its agent must ask the user first.
- **A bearer token never falls back to the cookie.** `POST /v1/notes` and `/mcp` accept only a bearer token. On other `/v1` routes, a request with a bearer token is that token's user or a 401. No token may manage tokens, users, or passwords, and a `notes` token gets a 403 on ledger routes (`docs/adr/0002-agent-doors.md`).
- **`ADMIN_EMAIL` alone decides who is admin**, checked on every request. `/admin` loads no budget, and an admin never sees another user's ledger; everyone else gets a 404 there (`docs/adr/0015-admin-area.md`).
- **Labs experiments write to the ledger only when the user presses a button that says what it will save**, through the core ledger functions. Each is off by default behind the user's own switch, and its routes answer 404 while it is off (`docs/adr/0013-labs.md`).
- **`/v1` JSON shapes stay stable.** Agents depend on them.
- Months are `YYYY-MM` in `America/La_Paz`.
- Never edit a shipped migration in `database/migrations`; append a new one.
- **No code comments**, in tests too. Use names and tests for what, `docs/adr/` for why, and a GitHub issue for a shortcut (`docs/adr/0001-no-code-comments.md`).

## Changing code

- When you add or restyle a screen or component, follow `DESIGN.md` and load the skill `unslopping-ui`. For a copy-only change, including toast and error text in Go, the "Words and formats" section of `DESIGN.md` is enough. `DESIGN.md` and `docs/adr/0007-web-ui-and-e2e.md` win over the skill.
- A change to a user journey updates its spec in `e2e/`.
- Every push to `main` deploys to production on Danma once the checks pass, and pending migrations run when the new release starts.
