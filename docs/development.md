# Developing and running Budget

YNAB-style envelopes for BOB and USD. Agents write notes through an HTTP door; Jev classifies; you confirm and cover on the plan.

See [the product spec](superpowers/specs/2026-11-11-budget-design.md).

## Run locally

Go 1.27.4 and Node 22. Built on [Laravel Go](https://laravel.com/go) with Inertia + Svelte.

```bash
npm install && npm run build
export ADMIN_EMAIL=you@example.com
export SESSION_SECRET=dev
export TYPESAFE_API_KEY=  # optional; drafts still work without Jev
export DATA_DIR=./data
export PORT=8080
go run . migrate --force
echo "$ADMIN_PASSWORD" | go run . set-up-admin   # at least 8 characters
go run .
```

Dev: run Go as above and `npm run dev` in another terminal; pages load assets from Vite while it runs. E2E: `npx playwright install chromium && npm run test:e2e`.

Contributors and agents: see `AGENTS.md` and `resources/js/AGENTS.md`.

## Door

```
POST /v1/notes
Authorization: Bearer bgt_…
Content-Type: application/json

{"text": "almuerzo 40 bs"}
```

Create a token in Settings after sign-in. It works only in the budget that is open when you create it. Confirm drafts in Inbox.

A token has one of two permissions:

- `notes` (the default, and every token created before permissions existed): `POST /v1/notes`, `/mcp`, and `GET /v1/me`.
- `full`: also the ledger under `/v1`, such as `GET /v1/plan`, `POST /v1/transactions`, `PATCH` and `DELETE /v1/transactions/{id}`, `POST /v1/assign`, and `POST /v1/drafts/{id}/confirm`. These write straight to the ledger, so the agent must ask you first.

No token can manage tokens, users, or your password. A request the token is not allowed to make gets a `403`. To change a token's permission, create a new one and revoke the old one.

`PATCH /v1/transactions/{id}` changes only the fields you send. Transfers, reconciliations, and transactions in closed accounts can't be edited or deleted.

The note may have no amount ("desayuno con queso y una coca"): Jev still picks a category and you type the amount on confirm. The `201` response is the draft plus `category` (null when Jev had no answer): its `available` this month, `available_after` this spend, `empty`, `ready_to_assign` in its currency, and a `notice` sentence an agent can repeat to you, such as "Draft saved under Comida, but it has no money this month (0.00 BOB). You can assign from Ready to Assign (1169.10 BOB) when you confirm."

MCP clients (Puck) use `POST /mcp` with the same bearer token: stateless Streamable HTTP, tools `add_note` (same as the notes door), `list_categories` (`empty_only`, `currency`), and `ready_to_assign`. Through MCP, agents can save drafts and read balances, never post or move money, whatever the token's permission. In Amp, add it as a remote MCP server with bearer auth.

## Sharing a budget

In Settings, the owner enters an email, picks view or edit, and sends the link it creates. The link works once, only for that email, for 7 days. While signups are open, someone without an account can create one from the link, and an admin approves it before they can sign in. With `REGISTRATION_DISABLED=true`, only approved accounts can be invited. See `docs/adr/0011-sharing-budgets.md`.

## Danma

`.github/workflows/deploy.yml` tests, builds the image with `crane`, and deploys, all on the self-hosted runner on Danma (`docs/adr/0009-deploy-on-danma.md`). On the VPS, `add-app.sh --name budget --domain … --port … --image ghcr.io/<owner>/budget:latest`. Secret: `DEPLOY_SSH_KEY`. Runtime env: `ADMIN_EMAIL`, `SESSION_SECRET`, `TYPESAFE_API_KEY` (the image sets `PORT=8080` and `DATA_DIR=/data`). Optional: `APP_URL=https://<domain>` to reject requests for other hosts, `TRUSTED_PROXIES=*` when the container is reachable only through the reverse proxy (so redirects and cookies follow its `X-Forwarded-Proto: https`), and `APP_KEY` (`base64:` + 32 random bytes) to stop deriving the encryption key from `SESSION_SECRET`.

`POSTHOG_PROJECT_TOKEN` turns on usage events and error tracking in PostHog; without it nothing is sent. `POSTHOG_HOST` defaults to `https://us.i.posthog.com`. See `docs/adr/0016-posthog.md` for what leaves the server.

`ADMIN_EMAIL` names the one account that can open `/admin`, where you approve, reject, suspend, and restore accounts. Registering that email does not make anyone admin: like any account, it waits for approval. Create it from the server, or recover it if it is locked out. The command sets its password, makes it active, and signs out its sessions:

```bash
echo "$ADMIN_PASSWORD" | podman exec -i budget /app set-up-admin
```

To move the role, change `ADMIN_EMAIL`, restart, and run the command again if the new account isn't approved yet. See `docs/adr/0015-admin-area.md`.

`REGISTRATION_DISABLED=true` closes registration: the login page drops its Register tab, and both register routes refuse new accounts. `set-up-admin` still works. Existing accounts keep working, and pending ones can still be approved. Remove it and restart to open registration again.

The container runs `/app serve-migrated`: it backs up the database if a migration is pending, applies it, then serves. The first Laravel deploy adopts the existing database in place (see `docs/adr/0008-laravel-go.md`); everyone signs in once, and agent tokens keep working.

## Moving in from YNAB

One-time import of YNAB plans (one per currency, BOB or USD) into an approved user's first budget, which must have no accounts or categories yet. The token comes only from `YNAB_PAT`. The import runs in one transaction, checks every account balance, every category's available per month, and Ready to Assign against YNAB, and rolls back on any difference. On Danma, inside the container:

```bash
export YNAB_PAT=...   # YNAB > Account Settings > Developer Settings
podman exec -e YNAB_PAT budget /app import-ynab you@example.com                                  # list plans
podman exec -e YNAB_PAT budget /app import-ynab you@example.com --plan <bob-id> --plan <usd-id> --dry-run
podman exec -e YNAB_PAT budget /app import-ynab you@example.com --plan <bob-id> --plan <usd-id>
```

Tracking (off-budget) accounts are skipped. Credit cards and split transactions abort the import.

## Back up and restore

Never copy `budget.db` by itself while the app runs: recent writes may still be in `budget.db-wal`. Use the command, which is safe while the app serves and refuses to overwrite a file:

```bash
podman exec budget /app backup /data/backups/$(date +%F-%H%M).db
```

The file lands in `/srv/budget/data/backups` on Danma. Copy it to another machine; a backup on the same disk does not survive losing the server.

Before applying migrations, the container writes `/data/backups/before-<migration>.db` by itself. To restore any backup: stop the container, move `budget.db`, `budget.db-wal`, and `budget.db-shm` out of `/srv/budget/data`, copy the backup there as `budget.db` with the same owner, and start the release you want. To undo a deploy that migrated, restore its `before-` file and start the previous image. See `docs/adr/0012-backups.md`.

## Reset a password

On Danma, inside the container. The new password is the first line of stdin; every session of that user is signed out, agent tokens keep working.

```bash
podman exec -i budget /app reset-password you@example.com
```
