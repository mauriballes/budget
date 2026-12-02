# Budget

YNAB-style envelope budgeting in BOB and USD for Mauricio and a few approved users. Agents post lazy notes through an HTTP door (`POST /v1/notes`), Jev (TypeSafe) suggests a category, and the user confirms each draft and covers overspending in the web UI. One Go binary with SQLite and the Svelte UI embedded, deployed to Danma.

- Product spec: `docs/superpowers/specs/2026-11-11-budget-design.md`
- Phase 2 spec and plan: `docs/superpowers/specs/2026-11-18-phase-2-design.md`, `docs/superpowers/plans/2026-11-18-phase-2.md`

## Layout

```
cmd/app/            main: env config, wiring, listen
internal/db/        SQLite open + numbered migrations (append only)
internal/money/     currencies and minor-unit amounts
internal/auth/      users, approval, sessions, agent tokens
internal/ledger/    accounts, categories, assign/cover, transactions, drafts, plan math
internal/notes/     amount + currency parser for notes
internal/jev/       TypeSafe classifier client (+ Fake for tests)
internal/httpapi/   /v1 routes, auth middleware, SPA fallback; integration tests
internal/static/    embedded UI build (dist/ is generated, committed)
web/                SvelteKit SPA (see web/AGENTS.md); e2e/ holds Playwright journeys
docs/adr/           decision records: why the code is the way it is
.agents/skills/     repo skills: adding-an-endpoint, adding-a-page, running-e2e, delete-comment
```

## Commands

```bash
go test ./...                        # unit + HTTP integration tests
cd web && npm run check              # svelte-check
cd web && npm run lint:comments      # no code comments (ratchet, docs/adr/0001)
cd web && npm run build              # writes internal/static/dist
cd web && npm run test:e2e           # build + Playwright journeys against the real binary
go run ./cmd/app                     # serves API + embedded UI on $PORT
amp orb services ensure              # in an orb: API on :8080 + Vite dev portal
```

Env: `PORT`, `DATA_DIR`, `ADMIN_EMAIL` (that email is auto-approved admin on register), `SESSION_SECRET`, `TYPESAFE_API_KEY` (optional; drafts still land without it). In the orb dev portal, register as `admin@example.com`.

## Rules

These come from the product spec. Breaking one is a bug even if tests pass.

- **Money is `int64` minor units plus a currency.** Never floats, in Go or JSON. `4000` with `BOB` means 40.00 Bs.
- **BOB and USD never mix.** Categories have a currency. Assign, cover, and transfers are same-currency only. Ready to Assign is computed per currency. There is no FX in the app.
- **Every ledger and auth query is scoped by `user_id`.** Methods take `userID` first. Another user's id must behave like a missing row.
- **Nothing posts without a user confirm.** Notes create drafts. Jev only suggests and never writes the ledger.
- **The notes door needs an agent token.** `POST /v1/notes` accepts only a bearer token, never the session cookie. Other user routes accept either, always as that token's user.
- Months are `YYYY-MM` in `America/La_Paz`.
- Migrations in `internal/db` are append-only. Never edit a shipped one.
- **No code comments** (`docs/adr/0001-no-code-comments.md`). Say what code does with names and tests, record why in `docs/adr/`, and file an issue instead of explaining a shortcut. `npm run lint:comments` fails on new comments.

## Changing code

- New endpoint (skill `adding-an-endpoint`): route in `httpapi`, method on `ledger.Store` (or `auth.Store`) taking `userID`, and an integration test in `internal/httpapi/server_test.go` that also checks another user can't reach it.
- New page or UI change: follow `web/AGENTS.md` (skill `adding-a-page`), rebuild with `npm run build` in `web/`, and commit `internal/static/dist` with the source.
- A change to a user journey (sign-in, plan, inbox → confirm → cover, transfer, reconcile, isolation) updates its spec in `web/e2e/` (skill `running-e2e`).
- Every push to `main` deploys to Danma via `.github/workflows/deploy.yml`, after Go tests, `npm run check`, `npm run lint:comments`, and e2e pass.
