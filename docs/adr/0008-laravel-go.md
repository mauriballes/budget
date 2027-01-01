# 8. Laravel Go

Status: accepted, 2026-12-02

## Context

The app was a hand-rolled `net/http` server with its own migrations, session store, and auth middleware, plus a SvelteKit SPA embedded in the binary that called `/v1` for everything. Mauricio moved it to Laravel Go (`go.laravel.com`, v0.1.0 beta) so routing, sessions, CSRF, validation, migrations, commands, and testing come from one framework, and the UI renders server-side props through Inertia instead of keeping its own copy of the ledger. The plan was reviewed by a second model (GPT-6.2 Sol) before each risky step; its findings are folded into the decisions below.

## Decision

- **Go 1.27.4.** Laravel Go v0.1.0 needs Go 1.27. The Go module is named `app`, the framework's convention.
- **The existing database is adopted, not rebuilt.** The first Laravel migration checks the legacy `schema_migrations` table: exactly versions 1 and 2 with the expected columns and indexes means the schema is already there, and the migration records itself and does nothing. An empty database gets the old schema created verbatim. Anything else stops the migration with an error, so a half-migrated or foreign database is never touched. The legacy tables (`sessions`, `users.password_hash`) stay as they are; the old binary can still open the database after the move, which keeps a rollback possible. That ended with the budgets migration (ADR 10); rolling back now means restoring a backup (ADR 12).
- **New tables for framework state.** Laravel's database sessions live in `web_sessions`, and `users.remember_token` is added, both in an appended migration. Old session cookies stop working, so everyone signs in once after the move. Agent tokens are unchanged and keep working.
- **`/v1` stays byte-compatible.** Handlers encode with `encoding/json` so agents see the same JSON. A request with a bearer token acts as that token's user or gets a 401; it never falls back to the cookie. Cookie requests that write need the XSRF token. `/v1/notes` and `/mcp` are bare routes (no session, no CSRF) that accept only an agent token.
- **The UI is Inertia + Svelte.** Pages get their data as props from handlers and write through web routes that validate and redirect back. The only browser `fetch` left is the payee suggestion through `/v1/suggest`. Built assets ship in the container's `public/` and are not embedded in the binary.
- **Env stays the same on Danma.** `APP_KEY` falls back to a key derived from `SESSION_SECRET`, `PORT` is honored when `SERVER_PORT` is unset, the database defaults to `DATA_DIR/budget.db` with one connection, and the trusted-host check is on only when `APP_URL` is set. Passwords keep bcrypt cost 10 so existing hashes verify unchanged. The framework's global input trimming is off, so notes and memos are stored as typed.
- **Migrate on start.** The container runs `serve-migrated`: `migrate --force`, then serve. A failed migration keeps the new release from serving.
- **Commands are framework commands.** `reset-password` and `import-ynab` keep their names and arguments, so `/app reset-password …` and `/app import-ynab …` work as before.

## Consequences

The framework is beta; an upgrade may change APIs and needs the full Go, e2e, and adoption tests. Confirming a draft became one database transaction while porting (ADR 4). Rehearsing the cutover against a copy of a production-shaped database is part of any later change to the adoption migration.
