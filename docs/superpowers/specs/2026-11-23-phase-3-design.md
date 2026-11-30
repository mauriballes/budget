# Budget phase 3 — move in from YNAB, then live in it

## Intent

Phases 1 and 2 built the app on empty test data. Phase 3 moves Mauricio's real YNAB history in, so he can stop using YNAB, and fixes what he found when he looked at his own data in the app.

A throwaway spike (2026-11-23) already loaded both of his YNAB plans into a scratch database through `ledger.Store`. Every account balance matched YNAB, every USD category matched in every month, and every BOB difference came from one rule (overspending, below). Using the app with real data produced the UI changes in this doc.

## Why

- History is the point of an envelope app: past months, what was assigned, where money went. Starting empty means running YNAB and this app side by side for months.
- With 56 BOB categories (12 of them retired) and 6 accounts (2 closed), the plan and the sidebar are hard to read. Problems that never showed up with test data are obvious with real data.
- Typing a transaction by hand should get the same help from Jev that agent notes get.

## Goals

1. **`app import-ynab`**: a subcommand on the server binary that pulls a user's YNAB plans through the YNAB API and imports accounts, category groups, categories, transactions, transfers, and monthly assignments. After the import, every number matches YNAB.
2. **Hidden categories**: a stored flag. Hidden categories leave the plan and the category pickers, and their history stays.
3. **Collapsible category groups** on the plan.
4. **Closed accounts**: a stored flag. Closed accounts are greyed out at the bottom of the sidebar and left out of the account pickers.
5. **Sidebar accounts** grouped by currency, with totals.
6. **Date picker**: a calendar popover in place of the browser's date input.
7. **Jev "Suggest"** on the account transaction form.

## Non-goals

- Ongoing sync with YNAB, or importing again into a plan that already has data. This is a one-time move.
- A web import page, or importing for users other than through the server command (approach 2 below; it can reuse this importer later).
- Targets, payees as a resource, cleared/reconciled flags, and scheduled transactions: YNAB has them and this app does not.
- YNAB credit cards, split transactions, and tracking (off-budget) accounts. Mauricio's plans have no credit cards, splits, or scheduled transactions. His one tracking account (Coop. San Martin) is skipped.
- Changing how this app handles overspending. Overspent categories stay red until covered (v1 design); the importer only reproduces what YNAB already did.

## Anti-goals

- A partial import: half the data in, the user no longer empty, and a re-run refused.
- An import that silently doesn't match YNAB.
- Duplicate data from running the command twice.
- The YNAB token in git, logs, the database, or the web app.
- Hiding or closing something that changes a balance. Hide and close only affect what is shown and offered.

## Constraints

- All money rules in `AGENTS.md` apply. YNAB milliunits convert to minor units by dividing by 10; any amount that does not divide evenly aborts the import (none do in Mauricio's data).
- Each YNAB plan has one currency. A plan whose currency is not BOB or USD is refused. At most one plan per currency per import.
- Migrations are append-only: the hidden and closed flags are a new migration.
- YNAB API: `https://api.ynab.com/v1`, Bearer token, 200 requests per hour. `GET /plans` and `GET /plans/{id}` (the whole plan in one response) are enough: 1 + one call per plan.
- `/v1` routes keep their shapes; this phase only adds fields and the routes named below.

## Approaches (import)

1. **A command on the server binary (chosen).** `app import-ynab <email>`, like the existing `reset-password` subcommand, with the token in `YNAB_PAT`. Least code; the token never touches the web app. Only someone with server access can run it, which is Mauricio.
2. **An import page in Settings.** Paste a token, pick plans, preview, import. Approved users could bring their own YNAB data, but it costs about three times the work: a page, an endpoint, token handling, and a preview step.
3. **Upload a YNAB file.** YNAB's CSV export has no monthly assignments, so this still needs the API, with the costs of approach 2.

Mauricio picked (1): the move is one-time and only for him. Approach 2 can wrap the same import code later.

The UI items each have one sensible way to build them; those choices are in How it works.

## How it works

### `app import-ynab`

```
YNAB_PAT=... app import-ynab mauricio@example.com                      # lists plans with id, name, currency
YNAB_PAT=... app import-ynab mauricio@example.com --plan <id> --plan <id> --dry-run
YNAB_PAT=... app import-ynab mauricio@example.com --plan <id> --plan <id>
```

On Danma it runs inside the app's container against the live `DATA_DIR` (exact `podman exec` line goes in the README).

- The user must exist and be active (register and get approved first).
- **Refuses if the user already has any accounts or category groups.**
- **All or nothing:** the whole import runs in one database transaction.
- **Checks itself before committing:** after writing, it compares against YNAB: every on-budget account balance, every category's available in every YNAB month, and Ready to Assign per currency for the current month. Any difference prints the list and rolls back. `--dry-run` does the same and always rolls back, so Mauricio can see the result first.
- It prints counts (accounts, categories, transactions, transfers, assignments, skipped rows) and the check result.

Mapping (from the spike, which this matches):

| YNAB | Here |
|---|---|
| Plan currency | Currency of every account and category from that plan |
| On-budget account (`checking`, `savings`, `cash`) | Account of the same type; `closed` → closed flag. Any other on-budget type aborts. |
| Off-budget account and its transactions | Skipped, counted in the summary |
| Category group, except "Internal Master Category" | Category group, same name and order |
| Category | Category, same name and order; `hidden`, or in a hidden group → hidden flag. Deleted ones are skipped. |
| Transaction to "Inflow: Ready to Assign", or with no category | Inflow to Ready to Assign (`category_id` NULL). A negative one (YNAB closing balances) uses kind `adjustment`. |
| Transaction with a category | Inflow or outflow in that category, with payee name and memo |
| Transfer between two on-budget accounts | One `Transfer` (YNAB lists both sides; import once) |
| Transfer to or from an off-budget account | An ordinary transaction on the on-budget side, with its category (or Ready to Assign) |
| Month `budgeted` per category | An assignment in that month when not zero |
| Category overspent at the end of month M | A catch-up assignment of the overspent amount in month M+1 (below) |
| Split transactions, credit card accounts | Abort with a clear message (not in Mauricio's data) |
| Deleted rows | Skipped |

**Overspending.** YNAB resets an overspent category to zero the next month and takes the amount out of Ready to Assign. This app keeps it red until covered. To reproduce what YNAB did, the importer adds, for each category with a negative YNAB `balance` at the end of month M, an assignment of that amount (positive) in month M+1. This applies only to finished months (M before the current La Paz month): an overspend in the current month stays red, as it does in YNAB today, and the user covers it. Ready to Assign here subtracts every assignment, so a catch-up dated in a future month would also break the check. Available and Ready to Assign then match YNAB in every month. That month's Assigned shows the catch-up on top of YNAB's `budgeted`. In the spike this was 6 categories from Jan and Apr 2026, Bs 1,169.10 in total.

### Hidden categories

- `categories.hidden` (0/1). `PATCH /v1/categories/{id}` accepts `hidden`. `GET /v1/categories` and `GET /v1/plan` return it.
- Hide and unhide live in the Settings category list.
- The plan leaves hidden categories out unless a "Show hidden" switch is on (shown greyed with a "Hidden" badge). **Exception:** a hidden category whose available is not zero in the shown month always shows, with the badge, so money (or an overspend) is never out of sight. Hidden categories still count in Ready to Assign math, as always.
- Category pickers (transaction form, confirm) don't offer hidden categories. Cover sources follow the plan rule: a hidden category with money is offered. Jev's criteria for notes and Suggest leave them out.
- A hidden category that still has money is allowed (YNAB allows it).

### Collapsible groups

Clicking a group header on the plan folds its categories away. A chevron shows the state, and the header is a button with `aria-expanded`. The state is per browser (localStorage, by group id), not stored on the server.

### Closed accounts

- `accounts.closed` (0/1). New `PATCH /v1/accounts/{id}` with `closed`; closing requires a zero balance (YNAB's rule). `GET /v1/accounts` returns it.
- Close and reopen live on the account page.
- Closed accounts are left out of the transaction, transfer, and confirm pickers. Their register still opens.

### Sidebar accounts

Grouped by currency, with a currency total in each header. Rows show the name and the balance without the currency code. Negative balances are red, and closed accounts are greyed at the bottom of their currency group without counting in the total.

```
BOB                     16,172.13
  Banco Ganadero         7,264.42
  Banco Economico        8,843.29
  Banco BCP                 64.42
  Banco Mercantil            0.00   (greyed, closed)
USD                        708.45
  Ugly Cash                708.45
```

### Date picker

One shared `DateInput` component (shadcn-svelte Calendar inside a Popover, a button showing the date) replaces `<Input type="date">` in the transaction form and the confirm form, the only two date fields today. It stays a `YYYY-MM-DD` string, with today (La Paz) as the default. Its button gets the field's label so e2e can find it.

### Jev Suggest

- New `POST /v1/suggest` with `{text, currency}` → `{category_id}` (null when Jev has no answer or is down). Session or agent token, as that user. The criteria code is shared with `POST /v1/notes`, not copied.
- On the account transaction form, a "Suggest" button next to Category sends the payee text and the account currency and fills in the category. It's disabled when the payee is empty. Nothing saves until the user presses Save.
- Integration test: the suggestion only comes from that user's categories, of that currency, not hidden.

### Testing with Mauricio

After the import code lands, Mauricio runs `--dry-run` against production, then the real import, then uses the app day to day. Production is expected to be empty for his user. If the import refuses because it isn't, the leftover test data is cleaned out first, and further experiments use a separate test account, not his. No reset command is built. The spike portal stays up until then for trying the UI changes. What he finds becomes follow-ups in this phase.

### Order

1. Migration + hidden/closed flags + API + Settings/account page controls (Go tests).
2. Importer (Go test with a small fixture YNAB plan covering each mapping row, including a transfer, an off-budget transfer, a negative RTA row, and an overspend).
3. Plan: hide hidden categories, Show hidden switch, collapsible groups.
4. Sidebar accounts.
5. Date picker.
6. Jev Suggest.
7. e2e updates: date fields now use the picker, plus a hide/close journey step.

Each step can ship to `main` alone.

## Calls made while writing this (correct if wrong)

- Overspend catch-ups only for finished months (Mauricio's data has none in November).
- Categories in a hidden YNAB group import as hidden (his USD "Archive" group). No hidden flag for groups here.
- A hidden category with a non-zero available still shows on the plan. None of his hidden categories has money today.
- All or nothing, plus the self-check that rolls back on any difference, plus `--dry-run`.
- Closing an account requires a zero balance.
- Hidden categories' money still counts; hiding is a view filter only.
- Collapse state is per browser, not per user on the server.
- Suggest uses the payee as the text, because the form has no memo field.
- The YNAB token is only read from the `YNAB_PAT` env var, never a flag, so it stays out of shell history and `ps`.

## Left to the builder

- How the importer writes inside one transaction (for example, `ledger.Store` methods that accept a `*sql.Tx`, or a store bound to a transaction).
- Package layout for the YNAB client and mapper (for example, `internal/ynab`).
- Exact JSON field names and component breakdown.
- How the plan shows the Show hidden switch, and the chevron and animation for collapsed groups.

## Follow-up (2026-11-30): smarter notes and covering from Ready to Assign

Mauricio's decisions after the production import:

- **Cover from Ready to Assign.** This reverses the v1 rule "do not pull from Ready to Assign on that tap". After a confirm overspends a category, the cover list offers Ready to Assign (that currency) first, then other categories. Picking it is `POST /v1/assign` into the overspent category for that month. The confirm response adds `ready_to_assign`.
- **Agents hear when a category is empty.** `POST /v1/notes` returns the draft plus `category`: available this month, available after the spend, `empty`, Ready to Assign, and a one-sentence `notice` the agent repeats. Nothing posts; it is still a draft.
- **Jev without an amount.** Jev runs on any non-empty note; the draft keeps its parse error until the user types the amount. With no currency in the note, the draft takes the suggested category's currency.
- **Jev learns from the user's history.** Each category's criteria lists up to 8 of that user's most frequent payees for it (from imported and confirmed transactions), and the instructions say notes are often in Spanish. Only that user's data is sent. When the payee is empty, the memo is the example; confirming a draft without a memo stores the note's text as the memo, so agent notes teach Jev too.
- A note that names a currency keeps it even when its amount is unusable; currency is inferred from the suggested category only when the note named none.


## Follow-up (2026-11-30): `/mcp`, the agent door for Puck

### Intent

Puck (and any MCP client) should talk to the budget through tools instead of being taught `curl`, a JSON shape, and a token in a prompt. The HTTP API stays the source of truth; `/mcp` is a thin layer over the same ledger methods, served by the same binary.

### Goals

1. `POST /mcp` speaks MCP over Streamable HTTP and exposes three tools: `add_note`, `list_categories`, `ready_to_assign`.
2. Mauricio adds it once in Amp as a personal remote MCP server with bearer auth; the agent token lives in an Amp secret, not in chats or prompts.
3. Every tool answer has a sentence Puck can say as is, plus structured data in minor units.

### Non-goals

- Confirming drafts, assigning, covering, or any other ledger write from an agent. Nothing posts without a user confirm; the user still confirms and assigns in the web UI. A later `assign` tool would be its own decision.
- SSE streams, server-initiated messages, sessions, resources, and prompts. Tools only.
- OAuth. Agent tokens from Settings are the credential.

### Transport

- `POST /mcp` takes one JSON-RPC message and answers with `Content-Type: application/json`. Stateless: no `Mcp-Session-Id`. `GET /mcp` and `DELETE /mcp` return 405, which the spec allows for servers without a stream.
- Methods: `initialize` (echo the client's `protocolVersion` when supported, else answer with the latest supported; capabilities `{tools: {}}`; serverInfo `budget`), `notifications/initialized` and other notifications (202, no body), `ping`, `tools/list`, `tools/call`. Anything else is JSON-RPC error -32601.
- A tool that fails on input (unknown account, bad currency) returns a result with `isError: true` and the message as text, so the agent can correct itself. Protocol problems are JSON-RPC errors.

### Auth

- Wrapped in `requireAgent`: bearer agent token only, the session cookie is refused, the same rule as the notes door. Every call runs as the token's user; another user's ids behave like missing rows, as everywhere else.
- No token or a bad one: HTTP 401 before any JSON-RPC handling.

### Tools

All amounts are `int64` minor units with a currency; the text formats them (`40.00 BOB`). The month is the current month in `America/La_Paz`.

**`add_note`** — "Save a spending note as a draft for the user to confirm. Notes can be in Spanish and need not include an amount."
- Input: `text` (required), `currency` (`BOB`|`USD`, optional), `account_id` (optional).
- Does exactly what `POST /v1/notes` does: parse, Jev suggestion, draft. `createNote`'s body moves into one method both handlers call, so the two doors can't drift.
- Output: structured = the same body as the 201 from `/v1/notes` (draft + `category`). Text = `category.notice` when there is a suggestion, else "Draft saved; no category suggested. Confirm it in the inbox." plus the parse error when there is one.
- Not read-only (creates a draft), idempotent: no.

**`list_categories`** — "List this month's budget categories with what is available, and which are empty."
- Input: `currency` (optional), `empty_only` (bool, optional).
- From `ledger.Plan` for the current month; hidden categories are left out, as in the pickers. Each item: `id`, `group`, `name`, `currency`, `assigned`, `activity`, `available`, `empty` (`available <= 0`).
- Text: one line per category, or "No empty categories this month." Annotated read-only.

**`ready_to_assign`** — "How much money is waiting to be assigned, per currency."
- No input. From the same Ready to Assign the plan shows. Structured: `[{currency, amount}]`. Text: "Ready to Assign: 1,250.00 BOB, 40.00 USD." Annotated read-only.

So Puck can say "Draft saved under Comida, but it has no money this month… Ready to Assign has 300.00 Bs", and answer "what's empty?" or "how much can I still assign?" on its own.

### Connecting Puck

1. Settings → Agent tokens → new token named `puck`.
2. Store it as a personal Amp secret (e.g. `BUDGET_AGENT_TOKEN`) through the secret prompt.
3. Add a personal remote MCP server: URL `https://<danma host>/mcp`, auth type bearer, that secret. Amp's remote MCP servers send it as `Authorization: Bearer …`.
4. `check-server` and `list-tools` from Amp show the three tools; then a real note from Puck.

### Testing

- Integration tests in `internal/httpapi/server_test.go` through `POST /mcp`: `initialize`; `tools/list` returns exactly the three tools; `add_note` creates the same draft `/v1/notes` would and its text is the notice; `list_categories` with `empty_only` returns only empty, visible categories; `ready_to_assign` matches `GET /v1/plan`; the session cookie and a missing token get 401; another user's token sees none of the first user's data; an unknown method is -32601; a notification gets 202.
- After deploy: Amp's `check-server`/`list-tools` against Danma, then one note from Puck in Spanish ("desayuno con queso y una coca 25 bs").

### Calls made while writing this (correct if wrong)

- **Hand-written JSON-RPC, no MCP SDK.** Stateless tools over one POST is about 150 lines; the official Go SDK would be the third direct dependency and brings sessions and streams this server doesn't use. If a client needs more of the protocol later, switch to the SDK then.
- **Drafts only.** Agents can read balances and save notes, not move money.
- **Hidden categories are left out** of `list_categories`, matching the pickers.
- **Same token as the notes door.** No separate MCP scope; a token that can post notes can read balances. Revoke a token in Settings to cut both.
