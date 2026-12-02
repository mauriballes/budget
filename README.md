# Budget

YNAB-style envelopes for BOB and USD. Agents write notes through an HTTP door; Jev classifies; you confirm and cover on the plan.

See [docs/superpowers/specs/2026-11-11-budget-design.md](docs/superpowers/specs/2026-11-11-budget-design.md).

## Run locally

```bash
export ADMIN_EMAIL=you@example.com
export SESSION_SECRET=dev
export TYPESAFE_API_KEY=  # optional; drafts still work without Jev
export DATA_DIR=./data
export PORT=8080
go run ./cmd/app
```

UI: `cd web && npm install && npm run build`, then reload. Dev: run Go, then `cd web && npm run dev` (Vite proxies `/v1`). E2E: `cd web && npx playwright install chromium && npm run test:e2e`.

Contributors and agents: see `AGENTS.md` and `web/AGENTS.md`.

## Door

```
POST /v1/notes
Authorization: Bearer bgt_…
Content-Type: application/json

{"text": "almuerzo 40 bs"}
```

Create a token in Settings after sign-in. Confirm drafts in Inbox.

The note may have no amount ("desayuno con queso y una coca"): Jev still picks a category and you type the amount on confirm. The `201` response is the draft plus `category` (null when Jev had no answer): its `available` this month, `available_after` this spend, `empty`, `ready_to_assign` in its currency, and a `notice` sentence an agent can repeat to you, such as "Draft saved under Comida, but it has no money this month (0.00 BOB). You can assign from Ready to Assign (1169.10 BOB) when you confirm."

MCP clients (Puck) use `POST /mcp` with the same bearer token: stateless Streamable HTTP, tools `add_note` (same as the notes door), `list_categories` (`empty_only`, `currency`), and `ready_to_assign`. Agents can save drafts and read balances, never post or move money. In Amp, add it as a remote MCP server with bearer auth.

## Danma

`Dockerfile` + `.github/workflows/deploy.yml`. On the VPS, `add-app.sh --name budget --domain … --port … --image ghcr.io/<owner>/budget:latest`. Secrets: `DEPLOY_HOST`, `DEPLOY_SSH_KEY`. Runtime env: `ADMIN_EMAIL`, `SESSION_SECRET`, `TYPESAFE_API_KEY`.

## Moving in from YNAB

One-time import of YNAB plans (one per currency, BOB or USD) into an approved user with no accounts or categories yet. The token comes only from `YNAB_PAT`. The import runs in one transaction, checks every account balance, every category's available per month, and Ready to Assign against YNAB, and rolls back on any difference. On Danma, inside the container:

```bash
export YNAB_PAT=...   # YNAB > Account Settings > Developer Settings
podman exec -e YNAB_PAT budget /app import-ynab you@example.com                                  # list plans
podman exec -e YNAB_PAT budget /app import-ynab you@example.com --plan <bob-id> --plan <usd-id> --dry-run
podman exec -e YNAB_PAT budget /app import-ynab you@example.com --plan <bob-id> --plan <usd-id>
```

Tracking (off-budget) accounts are skipped. Credit cards and split transactions abort the import.

## Reset a password

On Danma, inside the container. The new password is the first line of stdin; every session of that user is signed out, agent tokens keep working.

```bash
podman exec -i budget /app reset-password you@example.com
```
