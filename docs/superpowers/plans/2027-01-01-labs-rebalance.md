# Labs: Rebalance implementation plan

Spec: `docs/superpowers/specs/2027-01-01-labs-rebalance-design.md`.

**Done looks like:** a switch in Settings shows Rebalance in the menu. An editor fills several overspent categories, sees Ready to Assign and the overspent total change, and saves every move with one button, on a computer and a phone.

**Must not change:** `/v1` shapes, MCP tools, shipped migrations, the plan page, and the Year plan switch when Rebalance is switched.

## 1. Switch

- Migration `add_labs_rebalance`: `users.labs_rebalance`, off by default.
- `PUT /settings/labs` takes optional fields and saves only those it receives.
- `middleware.RebalanceLab` answers 404 while the switch is off.

## 2. Applying the moves

- `internal/ledger/rebalance.go`: `PlanFingerprint` hashes one currency of a `MonthPlan`. `Rebalance` recomputes it inside the transaction, refuses a mismatch, then saves each move through `Assign` or `Cover`.
- A move has `from`, `to`, and `amount`. `0` stands for Ready to Assign.
- `GET /rebalance` sends the month's groups and a fingerprint per currency. `POST /rebalance` takes the month, currency, fingerprint, and moves.

## 3. Screen

- `lib/rebalance.ts` holds the sums: what each place needs, the net effect of the lines, and what blocks Apply.
- `pages/Rebalance.svelte` keeps the draft and the currency. `components/rebalance/` has the summary, the row, the categories that give money, and the bar with Discard and Apply.
- The draft stores only the lines the user touched, so new balances after a refused Apply show up without losing them.
- `month-header.svelte` keeps the month arrows and hides its Ready to Assign.

## 4. Checks

- Feature tests from the spec, plus the viewer and guest route lists.
- One e2e journey tagged `@phone`.
- Look at the rendered page on a computer and at 390px: empty, filled, short, refused, view only, Settings.

## 5. Docs

ADR 13, `AGENTS.md`, `resources/js/AGENTS.md`, `DESIGN.md`.
