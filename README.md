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

## Danma

`Dockerfile` + `.github/workflows/deploy.yml`. On the VPS, `add-app.sh --name budget --domain … --port … --image ghcr.io/<owner>/budget:latest`. Secrets: `DEPLOY_HOST`, `DEPLOY_SSH_KEY`. Runtime env: `ADMIN_EMAIL`, `SESSION_SECRET`, `TYPESAFE_API_KEY`.
