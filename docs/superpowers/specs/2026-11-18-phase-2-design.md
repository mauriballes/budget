# Budget phase 2 — structure for humans and agents

## Intent

v1 works, but the frontend is one 621-line `App.svelte`: every page, all state, hash routing, and 340 lines of hand-written CSS. Mauricio finds it hard to read, and agents have no obvious place to put new code, so it keeps growing in one file. The Go side is already split into packages and is fine.

Phase 2 gives the frontend a structure that explains itself, writes down the project rules for agents, and adds browser tests so agents can change the UI without breaking the daily loop.

## Why

- Reading the code should feel like reading the app: one folder per screen, one file per piece.
- Agents should follow a convention they already know, not one we have to teach and police.
- The money rules (integer minor units, BOB/USD never mix, `user_id` scoping, nothing posts without confirm) live only in the v1 spec today. Agents need them where they work.
- No test touches the UI today. A rewrite without browser tests is a gamble.

## Goals

1. **Frontend on SvelteKit in SPA mode** (chosen approach, below), Svelte 5 runes, TypeScript, Tailwind v4, shadcn-svelte (Bits UI). Same features as v1, real URLs instead of `#page`.
2. **Agent guidance:** root `AGENTS.md`, `web/AGENTS.md`, and a few repo skills for the recurring jobs.
3. **E2E tests** with Playwright against the real Go binary, run in CI.
4. **Backend tidy-up** so `server.go` and `ledger.go` read by resource, without changing behavior.
5. **Orb setup** so any agent thread starts with Go, Node, and a running dev portal.

## Non-goals

- New product features (targets, reports, MCP, more currencies). Phase 2 is parity plus structure.
- A backend rewrite, new Go packages per resource, or a different router/ORM.
- Server-side rendering. The UI stays static files embedded in the Go binary.
- Pixel-matching the v1 look. Visual design may change as long as inbox → confirm → cover stays obvious.

## Anti-goals

- A new single big file anywhere (a 600-line `+page.svelte` or `lib/api.ts` is the same problem).
- Folder conventions that only make sense after reading a long doc.
- Breaking the Danma deploy: `CGO_ENABLED=0`, one binary, `embed.FS`, `internal/static/dist` checked in.
- E2E tests that call a real TypeSafe/Jev or flake on timing.

## Constraints

- Danma deploy unchanged: Dockerfile builds the web, copies `internal/static/dist`, builds Go. CI and `deploy.yml` keep `go test ./...` and the web build.
- `internal/static/dist` stays committed (it is today) so `go build` works without Node.
- Existing `/v1` routes do not change shape in phase 2. The one addition is `POST /v1/cover` (below).
- The Go server already returns `index.html` for any non-`/v1` path that is not a file, so SPA deep links (`/inbox/12`) work without Go changes.

## Approaches

1. **SvelteKit in SPA mode (chosen).** `adapter-static` with `fallback: 'index.html'`, `ssr = false`, output to `internal/static/dist`. A folder per URL under `src/routes`, shared code under `src/lib`. Agents and the shadcn-svelte docs already know this layout. Costs a bigger migration.
2. **Plain Vite with feature folders and a small hash router.** Smaller change, but the layout is our own convention that AGENTS.md has to teach and enforce, which is the drift we want to avoid.
3. **Only split `App.svelte` into components.** Fastest; routing and shared state stay in one place and the big file grows back.

Mauricio picked (1) because the folder layout itself is the documentation.

## How it works

### Frontend layout

```
web/
  src/
    routes/
      +layout.ts            ssr = false, prerender = false
      +layout.svelte        app shell: sidebar, month + RTA header, auth gate
      login/+page.svelte    sign in / register (pending message)
      +page.svelte          plan (default page)
      inbox/+page.svelte    draft list
      inbox/[id]/+page.svelte   confirm + cover
      accounts/+page.svelte     account list, add account, transfer
      accounts/[id]/+page.svelte register, add transaction, reconcile
      settings/+page.svelte categories/groups, agent tokens
      admin/+page.svelte    pending users (admin only)
    lib/
      api/                  client.ts (fetch wrapper) + one file per resource
                            (accounts.ts, categories.ts, plan.ts, drafts.ts, tokens.ts, admin.ts, auth.ts)
      money.ts              minor units ↔ display, month helpers
      state/                shared runes state (.svelte.ts): session/me, current month
      components/ui/        shadcn-svelte generated components, not hand-edited
      components/<feature>/ app components by feature (plan/, inbox/, accounts/, …)
  e2e/                      Playwright specs
```

- The login page lives outside the shell; the shell redirects to `/login` when `GET /v1/me` is 401.
- Each page loads its own data. Shared state is only what more than one page needs (me, month, draft count for the badge, accounts for the sidebar).
- Mobile-first for the inbox and confirm pages; the plan table may scroll horizontally on phones.
- Rule of thumb for size: a component that passes ~200 lines gets split.

### shadcn-svelte usage

Components are added with the shadcn-svelte CLI into `lib/components/ui`. Expected set: Button, Input, Label, Select, Card, Table, Dialog/Sheet, Badge, Tabs, Sonner (toasts), Combobox for "cover from…". Money inputs are one shared component that converts to minor units on the way out.

### Agent guidance

- **Root `AGENTS.md`:** what the app is (one paragraph), how to run, test, build; the money rules; isolation rule (every ledger query scoped by `user_id`); confirm-before-post; "rebuild and commit `internal/static/dist` after UI changes"; where specs/plans live.
- **`web/AGENTS.md`:** the folder layout above, runes only (no `$:`/stores), one API file per resource, don't hand-edit `components/ui`, selectors for e2e (roles and labels).
- **Repo skills** (`.agents/skills/`):
  - `adding-an-endpoint`: route in `httpapi`, method in `ledger`, `user_id` scoping, integration test, API client file.
  - `adding-a-page`: route folder, data loading, components, nav link, e2e journey.
  - `running-e2e`: build, start the binary with a temp `DATA_DIR` and the Jev stub, run Playwright, read the report.
- **Orb setup:** `.agents/setup` installs Go and Node deps and Playwright browsers; `.amp/services.yaml` runs the Go API and the Vite dev server with a portal.

### Cover after confirm

Today cover only exists as an optional `cover_from_category_id` on confirm, so the user has to pick a source before knowing whether the spend overspends, and the v1 UI gives up with "cover on the plan." Phase 2 adds one endpoint (Mauricio's decision):

- `POST /v1/cover` with `{from_category_id, to_category_id, month, amount}`, session auth, wrapping the existing `ledger.Cover` in one database transaction.
- It rejects: categories not owned by the user, different currencies, from == to, amount ≤ 0, bad month. Covering may leave the source short; that is allowed, as in v1.
- Confirm flow becomes: confirm → response shows `overspent` and `cover_candidates` → user picks a source (Combobox, defaults the amount to the overspend) → `POST /v1/cover`, or skips and the category stays red.
- `cover_from_category_id` on confirm stays for API compatibility; the new UI does not use it.
- Go integration tests cover success, cross-currency rejection, and another user's category rejection.

### E2E

- Playwright starts the built Go binary on a free port with a fresh temp `DATA_DIR` and `ADMIN_EMAIL` set.
- Jev is stubbed: Go gets a `JEV_BASE_URL` override (defaults to the TypeSafe URL) and the test harness runs a tiny stub that answers with a fixed category. This is the only Go change for e2e.
- Journeys (one spec each):
  1. register → admin approves → user signs in; pending and rejected users cannot.
  2. create BOB and USD accounts and categories → assign each Ready to Assign → plan shows both currencies separately.
  3. agent token → `POST /v1/notes` → draft in inbox with suggestion → confirm → overspend shown → cover from another category via `POST /v1/cover` → both categories' available updated on the plan.
  4. confirm without cover leaves the category red; dismiss posts nothing.
  5. same-currency transfer, reconcile.
  6. user B sees none of A's accounts, drafts, or tokens.
- Desktop and a phone viewport for journeys 3 and 4. Run in CI after the Go tests.

### Backend tidy-up

Same packages, same behavior, split files by resource:

- `httpapi`: `server.go` (Server, Handler, routes, helpers), `auth_handlers.go`, `accounts.go`, `categories.go`, `plan.go`, `tokens.go`, `drafts.go`, `static.go`.
- `ledger`: `store.go` (Store, shared helpers), `accounts.go`, `categories.go`, `transactions.go`, `drafts.go`, `plan.go`.
- Existing Go integration tests pass unchanged; that is the check.

### Order

1. Root `AGENTS.md` and orb setup (cheap, helps the rest). Own PR.
2. Backend file split (pure move, existing tests prove it). Own PR.
3. `POST /v1/cover` with Go tests. May ride with step 2's follow-up or the UI branch.
4. SvelteKit scaffold + shadcn-svelte, port pages to parity, remove `App.svelte`.
5. Jev stub (`JEV_BASE_URL`) + Playwright journeys, added to CI.
6. `web/AGENTS.md` and the three skills, written against the code as it ended up.

### Rollout

Every push to `main` deploys to Danma, and the old Vite app and SvelteKit cannot both own `internal/static/dist`. Steps 4–6 live on **one branch, one PR** (Mauricio's decision). It merges only when the new UI does everything the old one does and the e2e journeys pass in CI. Until then `main` keeps serving v1. Old `#page` links are not redirected; the app is personal and bookmarks are few.

## Calls made while writing this (correct if wrong)

- TypeScript in the frontend: types help agents keep API shapes straight.
- Jev stub runs need a dummy `TYPESAFE_API_KEY` too, because the client refuses to call without one.
- `accounts/[id]` is new UI on the existing `GET /v1/accounts/{id}/transactions`, which v1 never showed.
- Backend split stays inside the current packages (Mauricio said the Go side is fine).

## Left to the builder

- Exact component breakdown inside each feature folder.
- Tailwind theme and colors; keep good contrast for red/overspent and green/funded.
- Whether shared state uses a context or module-level `.svelte.ts` state.
- Playwright helpers/fixtures shape, and whether journeys seed via API or UI (UI for the step being tested, API for setup).
- Exact wording of AGENTS.md and skills.
