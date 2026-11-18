---
name: adding-a-page
description: Adds a screen to the budget web UI (SvelteKit route, feature components, nav link, e2e journey) following web/AGENTS.md. Use when asked to add or restructure a page, view, or screen in web/.
---

# Adding a page

Read `web/AGENTS.md` first. Use `/inbox/[id]` as the worked example:

- `web/src/routes/(app)/inbox/[id]/+page.svelte`: reads the param, picks data from `budget` state, and chooses which component to show.
- `web/src/lib/components/inbox/confirm-form.svelte` and `cover-panel.svelte`: the forms, each owning its own fields and API call.

## Steps

1. **Route.** Create `web/src/routes/(app)/<path>/+page.svelte` (inside `(app)` so it gets the auth gate and shell; only `login` sits outside). Add `<svelte:head><title>… · Budget</title></svelte:head>` and one visible heading.
2. **Data.** Shared data (plan, accounts, drafts, month) comes from `#lib/state/budget.svelte.js`. Page-only data loads in the page via `lib/api` wrapped in `attempt()`. When the page needs a route that doesn't exist yet, use the `adding-an-endpoint` skill.
3. **Components.** Put forms and tables in `web/src/lib/components/<area>/`. Build from `#lib/components/ui/*` plus `MoneyInput`, `FieldSelect` and `AvailableBadge`. Every input gets a `<Label for>`. After a ledger write, call `budget.refresh()`.
4. **Nav.** If the page is top-level, add it to `links` in `web/src/lib/components/shell/app-nav.svelte`.
5. **Look at it.** With `amp orb services ensure` running, open the page at desktop width and at 390px wide, and check empty, filled and error states.
6. **E2E.** Add or extend a journey in `web/e2e/` for what the page lets a user do (see the `running-e2e` skill). Tag with `@phone` if it belongs in the daily phone loop.
7. **Finish.** Run `npm run check` (0 errors, 0 warnings), `npm run build`, and commit the source together with `internal/static/dist`.
