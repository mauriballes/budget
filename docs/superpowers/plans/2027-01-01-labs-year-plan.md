# Labs and year plan implementation plan

Spec: `docs/superpowers/specs/2027-01-01-labs-year-plan-design.md`. Mockup: [Year plan mockup](https://ampcode.com/artifacts/year-plan-mockup-d390369c-e098-4645-ab41-2e0bd00df75b).

**Done looks like:** one click on a switch in Settings shows Year plan in the menu, and one click hides it again with every plan kept. An editor can make a year fit by moving an item, on desktop and phone. Nothing in the year plan changes the real budget.

**Must not change:** `/v1` shapes, MCP tools, shipped migrations, and what users with Labs off see, apart from the new Settings card.

## 1. Storage and math

- Migration `add_year_plans`: `users.labs_year_plan`, `year_plans`, `year_plan_incomes`, `year_plan_items`. Every table carries `budget_id`, so `EraseExpiredBudgets` only needs the three names, before `categories`.
- `internal/ledger/yearplan.go` reads a plan and computes its months. `yearplan_edit.go` creates, edits, and deletes. Both reuse `goalProgress`, `groups`, and `monthsThrough`.

## 2. Labs switch and routes

- `PUT /settings/labs` sits with the user's own settings, outside `EditBudget`, so a viewer can use it.
- `middleware.YearPlanLab` answers 404 when the switch is off. It runs before `EditBudget`.

| Route | Does |
|---|---|
| `GET /year-plan?currency=USD` | The page |
| `POST /year-plans` | Create, copying targets and goals |
| `PATCH /year-plans/{id}` | Start month and starting money |
| `PUT /year-plans/{id}/income` | Monthly income and the months that differ |
| `DELETE /year-plans/{id}` | Delete |
| `POST /year-plans/{id}/items` | Add an item |
| `PATCH`, `DELETE /year-plan-items/{id}` | Edit or delete an item |

- `auth.user.labs.year_plan` is shared with every page, so the menu follows the switch without a reload.

## 3. Screens

- `components/settings/labs.svelte`, high in Settings so the switch is easy to find.
- `pages/YearPlan.svelte` with `components/year-plan/`: create form, summary, table (from `lg` up, where 12 months fit), phone lists, and one dialog for the item, income, start, and delete forms.
- `month-header.svelte` shows the page's name here instead of the month arrows and Ready to Assign.

## 4. Checks

- Feature tests from the spec, the viewer route list, the guest list, and budget erasing.
- One e2e journey, tagged `@phone`: switch on, create, see the short month, move the item, switch off and on, plan still there.
- Look at the rendered page on desktop and at 390px: empty, short, fits, view only, dialogs, Settings.

## 5. Docs

ADR 13 (what Labs is and how an experiment leaves it), `AGENTS.md`, `resources/js/AGENTS.md`, `DESIGN.md`.
