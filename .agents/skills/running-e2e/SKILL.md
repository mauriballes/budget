---
name: running-e2e
description: Runs and writes the budget app's Playwright end-to-end journeys against the real Go binary with a stubbed Jev classifier. Use when running e2e tests, debugging an e2e failure, or adding a journey.
---

# Running e2e

## Run

```bash
cd web
npm run test:e2e                              # build UI, then all journeys via `go run ./cmd/app`
npx playwright test e2e/isolation.spec.ts     # one spec (UI must already be built)
E2E_BINARY=/tmp/budget npx playwright test    # prebuilt binary, as CI does
```

`web/playwright.config.ts` starts two servers:
- `e2e/jev-stub.mjs` on :8191. It picks the first category (by label) whose name appears in the note, else answers no choice, so the draft gets no suggestion. Same request and response shape as `internal/jev`.
- The Go app on :8181, with a fresh `DATA_DIR` in the temp directory, `ADMIN_EMAIL=admin@e2e.test`, a dummy `TYPESAFE_API_KEY`, and `JEV_BASE_URL` pointing at the stub.

The `desktop` project runs every spec. `phone` (Pixel 7) runs only tests tagged `@phone`.

If a port is busy, a stale run is still alive: `lsof -i :8181 -i :8191`.

## Debug a failure

- `npx playwright show-trace test-results/<test>/trace.zip` shows each step, the DOM and network.
- In CI, download the `playwright-report` artifact from the failed run.
- A UI change that isn't showing up usually means a stale build. `npm run test:e2e` rebuilds; plain `npx playwright test` does not.

## Write a journey

One spec per user goal in `web/e2e/`. Use `e2e/helpers.ts`:
- `signInNewUser(page, tag)` gives each test its own approved user, so tests run in parallel safely.
- `seed(page, {accounts, categories})` sets up through `/v1`, with amounts in minor units.
- `api(page)` calls `/v1` with the page's session. Agent notes go through `page.request.post('/v1/notes', { headers: { Authorization: 'Bearer …' } })`.
- `available(page, 'Groceries')` and `choose(page, 'Label', 'Option')`.

Rules:
- Drive the step under test through the UI. Seed everything else through the API.
- Find elements by role and label (`getByRole`, `getByLabel`). If one has no accessible name, fix the component.
- Assert exact money worked out by hand in a comment (`30.00 available - 50.00 = -20.00`), not just that something rendered.
- No `waitForTimeout`. Use web-first assertions (`await expect(...)`).
- Before trusting a new journey, break the code it covers once and watch it fail.
