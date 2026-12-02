---
name: running-e2e
description: Runs and writes the budget app's Playwright end-to-end journeys against the real Laravel Go binary with a stubbed Jev classifier. Use when running e2e tests, debugging an e2e failure, or adding a journey.
---

# Running e2e

## Run

From the repository root:

```bash
npm run test:e2e                              # vite build, then all journeys via `go run .`
npx playwright test e2e/isolation.spec.ts     # one spec (assets must already be built)
go build -o /tmp/budget . && E2E_BINARY=/tmp/budget npx playwright test    # prebuilt binary, as CI does
```

In an orb (about 2 GB of RAM), stop the dev services first (`amp orb service stop vite`, `amp orb service stop api`) and build with `GOMAXPROCS=2 go build -p 1`. A running Vite dev server writes `public/hot`, which makes pages load assets from it instead of `public/build`.

`playwright.config.ts` starts two servers:
- `e2e/jev-stub.mjs` on :8191. It picks the first category (by label) whose name appears in the note, else answers no choice, so the draft gets no suggestion. Same request and response shape as `internal/jev`.
- The app on :8181 (`migrate --force`, then serve), with a fresh `DATA_DIR` in the temp directory, a fixed `APP_KEY` and `APP_URL`, `ADMIN_EMAIL=admin@e2e.test`, a dummy `TYPESAFE_API_KEY`, and `JEV_BASE_URL` pointing at the stub.

The `desktop` project runs every spec. `phone` (Pixel 7) runs only tests tagged `@phone`.

If a port is busy, a stale run is still alive: `lsof -i :8181 -i :8191`.

## Debug a failure

- `npx playwright show-trace test-results/<test>/trace.zip` shows each step, the DOM and network.
- In CI, download the `playwright-report` artifact from the failed run.
- A UI change that isn't showing up usually means a stale build. `npm run test:e2e` rebuilds; plain `npx playwright test` does not. A 419 means a write went out without the `X-XSRF-TOKEN` header.

## Write a journey

One spec per user goal in `e2e/`. Use `e2e/helpers.ts`:
- `signInNewUser(page, tag)` gives each test its own approved user, so tests run in parallel safely.
- `seed(page, {accounts, categories})` sets up through `/v1`, with amounts in minor units.
- `api(page)` calls `/v1` with the page's session and adds the XSRF header to writes. Agent notes go through `page.request.post('/v1/notes', { headers: { Authorization: 'Bearer …' } })`.
- `available(page, 'Groceries')` and `choose(page, 'Label', 'Option')`.

Rules:
- Drive the step under test through the UI. Seed everything else through the API.
- Find elements by role and label (`getByRole`, `getByLabel`). If one has no accessible name, fix the component.
- Assert exact money worked out by hand in a comment (`30.00 available - 50.00 = -20.00`), not just that something rendered.
- No `waitForTimeout`. Use web-first assertions (`await expect(...)`).
- Before trusting a new journey, break the code it covers once and watch it fail.
