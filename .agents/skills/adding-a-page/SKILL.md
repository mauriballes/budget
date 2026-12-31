---
name: adding-a-page
description: Adds a screen to the budget web UI (Laravel Go handler, web route, Inertia Svelte page, feature components, nav link, feature test, e2e journey) following resources/js/AGENTS.md. Use when asked to add or restructure a page, view, or screen.
---

# Adding a page

Read `resources/js/AGENTS.md` first. Use `/inbox/{id}` as the worked example:

- `handlers/drafts/drafts.go` (`Show`): loads the draft for `pages.BudgetID(r)`, returns `pages.NotFound` for a missing or foreign id, and calls `inertia.Render("Inbox/Show", inertia.Props{…})`.
- `handlers/confirmations/confirmations.go` (`Store`): the form post. Binds the body, calls the ledger, returns `pages.Invalid(field, err)` on a ledger error, flashes the result with `inertia.Flash`, and redirects back to the page, which reads it from `page.flash`.
- `resources/js/pages/Inbox/Show.svelte`: takes the props and chooses which component to show.
- `resources/js/components/inbox/confirm-form.svelte` and `cover-panel.svelte`: the forms, each owning its fields and its `useForm` post.

## Steps

1. **Handler.** Add `handlers/<resource>/<resource>.go` (one package per resource, named after it). Read with `internal/ledger` functions using `r` as the context and `pages.BudgetID(r)`; another user's id must render `pages.NotFound`. Shared props (user, open budget, month, accounts, Ready to Assign, inbox count) already come from `pages.Share`; pass only page data.
2. **Routes.** In `routes/web.go`, inside the `auth.Authenticate{}` group (admin pages inside `users.AdminOnly{}`): `route.Get("/path", pkg.Show)` and one route per write (`Post`/`Patch`/`Delete`). Writes return `web.Back()` (or `web.Redirect`) and report success with `pages.Toast`.
3. **Page.** Create `resources/js/pages/<Name>.svelte` matching the name passed to `inertia.Render`. Add `<svelte:head><title>… · Budget</title></svelte:head>` and one visible heading. Add the prop types to `#lib/types.js`.
4. **Components.** Put forms and tables in `resources/js/components/<area>/`. Build from `#components/ui/*` plus `MoneyInput`, `FieldSelect` and `AvailableBadge`. Every input gets a `<Label for>`. Writes use `useForm(...).post(url, { preserveScroll: true })` or `router.post(url, data, toastErrors)`; show `form.errors` next to the field. Inertia reloads the props after each write, so there is nothing to refresh by hand.
5. **Nav.** If the page is top-level, add it to `links` in `resources/js/components/shell/app-nav.svelte` (and `tab-bar.svelte` if it belongs in the phone's daily loop).
6. **Test the server side.** Extend `tests/feature/pages_test.go`: guests redirect to `/login`, another user's id is a 404, admin pages are 403 for members, and a rejected write returns its field error.
7. **Look at it.** With `amp orb services ensure` running, open the page at desktop width and at 390px wide, and check empty, filled and error states against the `unslopping-ui` skill.
8. **E2E.** Add or extend a journey in `e2e/` for what the page lets a user do (see the `running-e2e` skill). Tag with `@phone` if it belongs in the daily phone loop.
9. **Finish.** `go vet ./... && go test ./...`, `npm run check` (0 errors, 0 warnings), `git add` new files, then `npm run lint:comments` and `npm run build`. Built assets are not committed.
