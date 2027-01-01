# Budget — design

Personal envelope budgeting for Mauricio and a few approved people, deployed on Danma. Replaces the current finance app (YNAB-shaped) with a plan that matches daily life in Bolivia: BOB and USD in one house, agents writing in through a door, classification in-app, confirm-before-post.

## Intent

YNAB’s method is right; the product around it is not. Capture is lazy (Grok / Telegram / anything → API). Classification should not depend on the agent being smart. Assignment, covering overspend, and looking at what’s left happen on a small web plan. Other people may use the same app, each on their own plan, after Mauricio approves them.

## Why

- Chat/agents are how expenses actually get recorded; a form is not.
- BOB and USD both exist in the same life; a moving dollar must not rewrite old months.
- Lazy notes (“almuerzo 40”) need a category, but a wrong silent file empties the wrong envelope.
- Advice that matters is “this overspends Groceries — cover from Dining?”, not a monthly essay.

## Goals

- Zero-based envelopes: every dollar (and boliviano) gets a job. Ready to Assign, category available, activity, covering overspend.
- One plan per user at first. Each **account** has a currency. Each **category** has a currency. BOB spending never hits USD envelopes and the reverse.
- Two Ready to Assign piles in that one plan (BOB and USD). Income in a currency jobs categories in that currency.
- Reports stay split per currency so USD/BOB drift does not rewrite history.
- A **door**: HTTP API is the source of truth. Agents POST lazy notes; they do not own the ledger. A thin MCP adapter may wrap the same API later; do not build a second backend.
- **Jev** (TypeSafe cloud) classifies a note into one of that user’s categories. App code parses amount and currency. The note may leave the VPS for that call.
- Every classified spend is a **draft** until the user confirms category (and account if needed) on the plan. Confirming is when overspend is shown and cover is offered.
- Cover = move money from another **same-currency** category into this one, or leave the category overspent (red). Do not pull from Ready to Assign on that tap.
- Several users, hard isolation. Mauricio is admin and **manually approves** registrations. No self-serve, no shared household envelopes.
- Accounts are checking, savings, and cash. Same-currency transfers between accounts (checking → savings) exist. No credit-card payment envelopes. No bank feeds (Bolivian banks). Agents + typing on the plan are import.
- Casa de cambio / FX stays **outside**. After cash actually moves banks, **reconcile** (“this account is now X”). Do not model an exchange trade.

## Non-goals

- Telegram, Grok, or any chat UI in this repo.
- In-app currency exchange or a rate book that moves envelopes.
- Shared plans / “YNAB Together”.
- Auto-posting a transaction without confirm.
- Plaid / bank sync.
- Credit-card float, payment categories, loan payoff, investment tracking.
- Targets, snooze, age of money, net-worth charts (later).
- Running Jev (or any LLM) on the VPS.
- Multiple plans per user in v1 (schema may allow a second plan later; UI does not).

## Anti-goals

- A wrong category silently emptying an envelope.
- FX leaking into Ready to Assign or into old-month reports.
- App git checkouts on the VPS; shipping by `git pull` on the box.
- Production traffic as Linux user `amp`.
- One user’s drafts, categories, or API tokens visible to another.

## Constraints

- Follow Danma `docs/provision-and-deploy.md`: Go API, SQLite at `/data` (`$DATA_DIR`), optional Svelte UI built by Vite and **embedded** in the Go binary (`embed.FS`, `CGO_ENABLED=0`, `modernc.org/sqlite`). Caddy on the host, rootless Podman, GHCR, GitHub Actions SSHs as `deploy` and runs `deploy-app`. No Postgres, no Docker Compose, no Rails on this VPS.
- Request path: Internet → Caddy :443 → `127.0.0.1:<port>` → container → SQLite in `/srv/<app>/data`.
- Personal VPS; treat it as dedicated. Secrets (TypeSafe key, session, agent tokens) in env / files mode 600, never in git.
- Currencies in v1: **BOB** and **USD** only. Amounts stored as integer minor units (centavos / cents).
- Timezone default `America/La_Paz` for “today” and month boundaries.
- UI language: **English** in v1 (brainstorm and copy were English).
- TypeSafe: `POST https://api.typesafe.ai/v1/systemone`, `TYPESAFE_API_KEY`. Classification is best-effort; if Jev is down, the draft still lands with no suggestion and the user picks a category.

## Approaches

Considered three ways to build it:

1. **Greenfield on Danma** (chosen). Go + SQLite + embedded Svelte, Jev behind the API, door as HTTP. Dual currency, drafts, per-user isolation, and deploy are first-class. We own the envelope mechanics.
2. **Actual Budget, then a door.** Fast screenshot of envelopes; dual-currency categories, isolated plans, approve-registrations, Jev drafts, and Danma’s Go/SQLite-in-the-binary story all fight the upstream product.
3. **Go templates, no Svelte.** Same backend as (1). Payday assigning works; the confirm-and-cover screen (the daily loop, including for people Mauricio approves) gets a worse UI for little savings.

Chose **(1)** because the weird parts *are* the product.

## How it works

### Users and admin

- Register with email + password. Account sits in `pending` until admin approves; then they can sign in.
- Admin is Mauricio. Bootstrap: `ADMIN_EMAIL` env; that email is admin when it exists (registering it, or a one-shot seed). Admin UI: pending list, approve / reject. Rejected users cannot sign in.
- Session cookie for the web plan. No OAuth in v1.
- Each user has exactly one plan in v1, created empty on first approval (or on first login after approve).

### Plan shape

- **Accounts:** name, type (`checking` | `savings` | `cash`), currency (`BOB` | `USD`), working balance. Register of transactions. Reconcile sets the cleared balance / working balance to a number the user types (YNAB-style “this account is actually X”), with an adjustment transaction, not a category spend.
- **Category groups** and **categories:** name, currency. A category only accepts transactions and assignments in that currency.
- **Ready to Assign** is not a category row the user edits; it is computed per currency: inflows to RTA minus assigned to categories of that currency.
- **Month:** calendar month in `America/La_Paz`. Assignment and available are per category per month, YNAB-style (leftover available rolls into next month).
- **Assign:** user moves money from that currency’s RTA into categories of that currency (or between categories of that currency). Cannot assign USD into a BOB category.
- **Transactions:**
  - Outflow / inflow on one account, with a category (or RTA inflow).
  - Transfer: two accounts, **same currency only**. No category. Does not touch RTA.
- Starting balance: inflow on the account, to RTA of that currency (user can then assign).

### Daily capture (the door)

`POST /v1/notes` (name up to the builder) authenticated as the user (agent token). Body is unstructured text plus optional hints (account id, currency). App:

1. Parses amount and currency in code (number + `bs`/`bob`/`usd`/`$`, or the optional hint). If parse fails, store the draft with an error for the user to fix on the plan.
2. Calls Jev `choice` over **that user’s categories** (instructions: which category this spend belongs to; criteria = category name + optional note). Do not send other users’ data. Optionally a second question for account if more than one account shares the currency.
3. Inserts a **draft** (not a posted transaction). RTA and available do not change.
4. Returns the draft id and the suggestion.

Agent tokens: per-user, created on the plan (“new token”), hashed at rest, shown once. A token only writes as that user. Web session cannot be used as a long-lived agent credential.

HTTP JSON API is v1. MCP, if added, is a wrapper over these routes — same auth, same drafts.

### Confirm and cover

Plan has an **inbox** of drafts.

Confirm screen shows: raw note, parsed amount, currency, suggested category (and account), current **available** in that category after this spend, and whether it **overspends**.

- User can change category / account / amount / date, then confirm.
- On confirm, the transaction posts. If the category’s available goes negative, offer **cover from…** a list of other categories in that currency with enough available (or any, leaving those short). Cover is an assignment move between categories in the current month. Skip cover → category stays red.
- Delete / dismiss draft: nothing posts.

No silent post. Jev never writes the ledger.

### Web plan (Svelte, embedded)

Enough to live without an agent:

- Inbox (drafts)
- Plan: groups, categories, assigned, activity, available, RTA per currency (two summaries)
- Assign
- Account registers, add transaction, transfer, reconcile
- Categories / accounts settings
- Agent tokens
- Admin pending users (admin only)

Payday work is here. Other approved people use this UI even if they never hook an agent.

### Recommendations (v1)

Only the in-the-moment cover prompt above. No weekly digest, no coaching model.

### Isolation and money

- Every row that belongs to a plan carries `user_id` (or `plan_id` uniquely owned by a user). Queries always scope. Tokens and sessions scoped the same way.
- Do not use float for money. Integer minor units + currency code.

## Deploy

Danma app named `budget` (slug). Domain is chosen at `add-app.sh` time, not in this doc. Dockerfile and `deploy.yml` from Danma templates. Env: `PORT`, `DATA_DIR`, `TYPESAFE_API_KEY`, `ADMIN_EMAIL`, session secret. SQLite file lives on the host volume; deploys do not wipe it.

## Left to the builder

- Exact route names, JSON shapes, table names, and Svelte structure.
- How aggressive the amount parser is (regex vs small state machine); it must fail into a draft, not a guess that posts.
- Jev prompt wording and whether to include recent merchant-like notes as extra state (do not leak other users).
- Password hashing, cookie flags, CSRF for the web forms/API.
- Whether MCP ships in the first deploy or immediately after the HTTP door (HTTP is required for v1).
- Visual design, as long as inbox → confirm → cover is obvious.
- Backup of the SQLite file (a plain file copy is not enough; see `docs/adr/0012-backups.md`).

## v1 cut

Ships when: a user can register, get approved, set BOB and USD accounts and categories, assign RTA, type a transaction, POST a note as an agent, confirm a Jev suggestion, cover overspend, transfer same-currency, reconcile, and see activity/available **per currency** — and a second user cannot see the first user’s data.

Out of v1: MCP, targets, extra currencies, multiple plans per user, bank import, credit cards, FX, chat UIs, reports beyond the plan numbers, weekly advice.
