# Labs and the year plan

Status: approved by Mauricio on 2027-01-01.

## Why

The plan page answers "what does my money do this month?". It cannot answer "does my year fit?". Mauricio wants to put some categories and goals in the first months, start others later, adjust amounts until they fit, and see how much is left at the end.

Labs is where a feature like this can be tried without becoming part of the core app.

## Goals

- A Labs section in Settings where each user turns experiments on for their own account.
- One experiment, the year plan: 12 months of expected income and planned amounts, with what is left each month and a running total.
- Moving an item to other months shows at once whether the year now fits.

## Non-goals

- An "apply" button, or any other way from the year plan into the real budget.
- Exchange rates, or one plan that mixes BOB and USD.
- Planned versus actual reports, several scenarios, charts, drag and drop, AI, and notifications.
- `/v1` routes or MCP tools for the year plan.

## Anti-goals

- The year plan never changes an assignment, target, goal, balance, or Ready to Assign.
- A later edit to the real budget never changes the amounts of a plan someone already balanced.

## Approaches

1. **A separate plan that starts as a copy of the budget (picked by Mauricio).** Nothing in the core app changes, and removing the experiment is easy. The copy can fall behind the budget.
2. **A plan that drives the real monthly targets.** Nothing to keep in step, but a target is one value per category today. It would need a target per month across the plan page, due days, goals, and `/v1`.
3. **A plan that reads targets and goals live.** No copy to fall behind, but editing a target or assigning money to a goal would change a balanced plan without warning.

Mauricio also chose 12 fixed months starting next month, with a start he can move, and one plan shared by everyone who can open the budget.

## What the user sees

### Labs in Settings

A "Labs" card with a switch for Year plan, off by default. The choice belongs to the user and applies to every budget they open, including budgets they can only view. Turning it off hides the page and keeps the plans.

With the switch on, "Year plan" appears in the sidebar, and on phones in the menu sheet. It stays out of the phone's tab bar, which holds the daily pages.

### Year plan page

One tab per currency. Each has its own plan, income, and totals. Six of the 12 months, in USD:

```text
Starts Feb 2027    Starting money 0.00    Left at the end of Jan 2028: 11,100.00

                       Feb    Mar    Apr    May    Jun    Jul
Income                6000   6000   6000   6000   6000   6000
Living costs          4500   4500   4500   4500   4500   4500
Emergency fund        1500   1500   1500      -      -      -
Laptop (2400 total)      -      -      -   1200   1200      -
Left / over              0      0      0    300    300   1500
Running total            0      0      0    300    600   2100
```

When the running total goes below zero, the page names the first month it happens and the amount, and every negative month is red with its minus sign.

- Without a plan, the tab explains what it does and offers "Create plan", with optional fields for monthly income and starting money. Without income, a new plan would open with every month in red. Someone who can only view the budget sees that there is no plan yet.
- An editor can change the start month, starting money, and income, and can add, edit, and delete items. Each save shows the new totals.
- "Delete plan" asks for confirmation and removes that currency's plan. Creating it again makes a fresh copy of the budget.
- On phones and narrow tablets, income and the items come first, as a list with their amounts and months, because that is where the plan is edited. The 12 months follow as a vertical list with income, planned, left, and running total.
- The header's month arrows and Ready to Assign are hidden here, because neither affects this page.

## Rules

### Months and totals

- A plan covers 12 months from its start month. A new plan starts next month in La Paz time.
- The start can move to any month. It never moves by itself. Income and items outside the 12 months are kept but not counted, and items with no month inside them are listed separately so they can still be edited.
- Left in a month is income minus planned amounts. The running total is the starting money plus every month's left so far.
- Starting money is 0 unless typed. The page does not offer Ready to Assign, which already subtracts money assigned to future months. The start month and starting money are edited together, because moving the start changes what the starting money means.

### Income

- A plan has one monthly income, and any month can have its own amount instead, including 0. Clearing a month's amount returns it to the monthly income.
- The income form explains money exchanged between currencies: count it only in the currency you end up with. Someone paid 6,000 USD who changes 2,000 USD enters 4,000 in the USD plan and the bolivianos they expect to receive in the BOB plan.

### Items

- An item is a category of the plan's currency or a typed name, so something can be planned before it has a category. A category item shows the category's current name.
- An item is monthly or a total:
  - A monthly item has an optional start month and an optional end month. Without a start it begins with the plan, and without an end it never stops. An item with neither, such as living costs, fills all 12 months even after the plan's start moves earlier or later.
  - A total needs both months and is split evenly across them. Cents that do not divide go to the earliest months, one each, so the parts add up exactly: 2,000.00 over three months is 666.67, 666.67, 666.66.
- A total split over months outside the plan counts only the parts inside it.
- The same category can have several items, and they add up. This is how one category gets different amounts in different parts of the year.
- Items without a start month come first, then the rest by start month. Ties keep the order they were added, so the phases read from top to bottom.

### The copy

Creating a plan copies the visible categories of that currency, once:

- A monthly target becomes a monthly item with no start or end month.
- A goal becomes a total for what is still missing as of the current month. It runs from the start month through the goal's month. A goal without a date spreads over the 12 months. A goal due before the start month goes entirely in the start month.
- A category without a target or goal, or with its goal already met, is not copied.

### Access

- With the switch off, the page and its writes answer as not found.
- Everyone who can open the budget and has the switch on sees the same plan. Owners and editors can change it. Viewers can only read it.
- The Labs switch is a setting of the user, so a viewer can change their own.

## What changes

- A migration adds `users.labs_year_plan`, off by default, and three tables:

| Table | Holds |
|---|---|
| `year_plans` | One row per budget and currency: start month, starting money, monthly income |
| `year_plan_incomes` | The months with their own income |
| `year_plan_items` | Category or name, monthly or total, amount, start month, end month |

- `internal/ledger` gets the year plan functions, scoped by `budget_id`. The server does all the math, and the page only shows it.
- Erasing a deleted budget after 30 days also erases its year plans.
- New web routes serve the page and its writes. The writes go behind `EditBudget`. The Labs switch goes with the user's own settings, outside it.
- ADR 0013 records what Labs is: off by default, per user, never changes ledger data, and each experiment either joins the core or is deleted.
- `DESIGN.md` and `resources/js/AGENTS.md` get the new icon and page.

## Tests

- Feature: left and running totals, including a surplus that covers a later shortfall and one that does not. Uneven splits, totals that cross the edge of the 12 months, a month with zero income, and moving the start both earlier and later.
- Feature: the copy, with a target, a dated goal partly saved, a goal without a date, a goal due before the start, a met goal, and a hidden category.
- Feature: creating, editing, and deleting a plan leaves the month plan, accounts, and Ready to Assign exactly as they were.
- Feature: a viewer reads and cannot write, another user's budget and category behave as missing, the switch off means not found, and erasing a budget removes its plans.
- E2E: turn on Labs, create a plan, set income, see the first negative month, move an item later, and see the year fit.

## Calls made while writing this (correct if wrong)

- The Labs choice is a plain column on the user. An earlier message proposed the framework's feature flags, but those save a default for every user the first time they are checked, even when a page is only being read.
- Each currency's plan is created, moved, and deleted on its own.
- "Delete plan" exists because the copy happens once, so starting fresh needs a way to remove the old one.
- A copied monthly target follows the plan when its start moves. A copied goal keeps the months it was given.
- Amounts are zero or more for income and starting money, and above zero for items.

## Left to the builder

- Route names, form layout, and how the components split.
- Exact wording, within `DESIGN.md` and the `unslopping-ui` skill.
