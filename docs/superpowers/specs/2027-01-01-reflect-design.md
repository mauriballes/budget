# Reflect

Status: approved by Mauricio on 2027-01-01.

Mockup: https://ampcode.com/artifacts/reflect-mockup-0f263c1a-6dfa-47dc-bf16-269a2693dbbc (its amounts are invented). Where the mockup and this document differ, this document wins.

## Why

Plan answers "what does my money do this month?". Nothing in the app looks across months. Mauricio wants to understand his money flow: what comes in, what goes out, what he buys, and whether his targets make sense.

## Goals

- See whether more money comes in than goes out, over six months.
- See where it went, and what changed from usual.
- Tell one big purchase from a change in habits.
- See which monthly targets no longer match real spending.

## Non-goals

- Special handling of money exchanged between BOB and USD. Mauricio manages that himself. Reflect counts each transaction as it was recorded.
- A Sankey diagram. The ledger does not record which income paid for which purchase.
- Forecasts, net worth, savings rate, custom date ranges, rankings by shop, and savings goals.
- `/v1` routes or MCP tools.

## Anti-goals

- Reflect never changes the ledger, a target, or an assignment.
- BOB and USD never share a total or a chart.
- An unfinished month never looks like a drop in spending.

## Approaches

1. **The server calculates everything when the page opens, and the page draws the charts with its own markup (recommended).** Edits to old transactions show at once, and the rules can be tested in Go. The charts are bars and one line, so no library is needed.
2. **Save monthly summaries in a table.** Faster with a very long history, but every edit to an old transaction would have to update them.
3. **Use a chart library.** Useful for zooming and complex charts, which this page does not have. It adds weight on phones and another style to match to `DESIGN.md`.

## What the user sees

Reflect is part of the core app, not Labs. Everyone who can open the budget can read it, including viewers.

- **Navigation:** Reflect follows Accounts in the sidebar, with the `chart-column` icon. On phones it takes the place of Settings in the tab bar. Settings stays in the menu.
- **Header:** month arrows and a BOB/USD switch. Ready to Assign is hidden here, because it covers all months.
- **First view:** the latest finished month with data, or the current month when there is none. It opens in BOB unless only USD has data. Future months cannot be opened.
- **Order on phones:** money flow, worth a look (or spending pace), where it went, targets. On desktop, money flow fills the width, with where it went on the left and the rest on the right.

### Money flow

Six months ending at the selected one, each with a bar for money in and a bar for spent. The title states the difference, such as "1,125.00 BOB more went out than came in". Tapping a month selects it.

When reconciliations or starting balances also changed the accounts that month, "Why accounts changed by a different amount" opens a short sum that ends at the real change in the accounts.

### Worth a look

Up to three short points about a finished month, from the fixed rules below. A point about a category opens that category. When no rule applies, it says "Nothing stands out."

### Spending pace

The current month shows this instead of "Worth a look": total spent by day against the usual total by the same day.

### Where it went

Groups sorted by spending, each with a mark at its usual amount. Opening a group shows its categories. Tapping a category opens its detail.

### Do your targets still fit?

Today's target against a typical month, listing targets that are off by more than 10%, largest difference first. The rest are only counted. The page never changes a target.

### Category detail

Six months of spending, with the number of purchases and the typical purchase under each month, today's target as a line, and the selected month's transactions. Back returns to the same month and currency.

## Rules

### What counts

- **Money in:** inflows without a category. Transfers, reconciliations, and starting balances do not count.
- **Starting balances:** the app marks its own with the memo "Starting balance". The YNAB import keeps YNAB's payee "Starting Balance" instead. Both are recognized, ignoring case, on any transaction without a category, positive or negative.
- **Reconciliations and other adjustments:** everything the app stores as an adjustment, except starting balances. For imported data this includes money YNAB took straight out of Ready to Assign, so the accounts sum uses this full name. YNAB's positive balance adjustments arrive as inflows, so its payees "Reconciliation Balance Adjustment" and "Manual Balance Adjustment" belong here too.
- **Money from an account that was not imported from YNAB:** counted as recorded, so without a category it is money in.
- **Spent:** everything posted to categories, minus refunds. Hidden categories and closed accounts count. A category with more refunds than purchases shows a negative amount and no bar.
- **Accounts sum:** money in minus spent, plus starting balances, plus reconciliations and other adjustments. It equals the change in that currency's accounts, through today for the current month.
- Drafts never count. Months follow La Paz time.

### Usual

- Usual is the median of the three months before the selected one. A month without spending in a category counts as zero.
- For the current month, both sides stop at today's day number. Transactions dated after today do not count yet, anywhere on the page. When an earlier month is shorter, its whole total is used.
- History starts at the first transaction in that currency. That first month may be incomplete, so it is shown but never used in a comparison. Until there are three usable months, the page shows actual amounts and says when comparisons start. Months before the first transaction show "no data".
- A difference of 10% or less reads "about usual".

### Points worth a look

In this order, with one point per category:

1. **Big change, at most two:** a category at least 25% above usual, where the rise is at least 5% of the month's spending. Largest rise first.
2. **One purchase explains it:** replaces the big-change text when one purchase is at least 60% of the rise, and without it the category is within 15% of usual. When usual is zero and the category had a single purchase, the text says so: "One purchase of 1,200.00 in Seguro Salud, which usually has no spending."
3. **Target passed, at most one:** spending at least 20% above today's target in the selected month and the two before it, in a category with at least 5% of the spending across those months.
4. **Bills:** the share of money in that went to categories with a due day. Shown from 30%, when there is still room.

### Targets

- A typical month is the median of three finished months, ending at the selected month, or at the last finished one when the current month is selected.
- Only visible categories with a monthly target and spending in all three months are compared. A target that saves for a yearly payment would otherwise look too high every month.
- The app keeps no history of targets, so the page always says "today's target".

### Purchases

A purchase is one outflow in a category. Its typical size is the median. Refunds appear in the transaction list and are not counted as purchases.

## What changes

- `internal/ledger` gets read-only functions for the page and the category detail, scoped by `budget_id`. Amounts stay in integer minor units.
- Two read-only web routes serve the page and the detail. A category from another budget answers as not found.
- New page components follow `resources/js/AGENTS.md`. The header and phone tabs change as described.
- No migration, new setting, or new dependency.
- ADR 0014 records these rules. `DESIGN.md` gets the icon and the chart colors, and the page lists in `AGENTS.md` and `resources/js/AGENTS.md` are updated.

## Tests

- Feature: a month with income, purchases, a refund, a transfer, a reconciliation, and both kinds of starting balance gives the right totals, and the accounts sum matches the balances.
- Feature: each point appears at its threshold and not just below it.
- Feature: the current month ignores later dates and compares the same days, including against a shorter month.
- Feature: one and two months of history, a hidden category, a closed account, and a yearly payment with a monthly target.
- Feature: BOB never affects USD, another user's budget and category stay out of reach, and a viewer can read the page.
- E2E, on desktop and phone: open Reflect, change month and currency, open a group and a category, and go back. Settings is still reachable on a phone.

## Calls made while writing this (correct if wrong)

- Reflect opens on the latest finished month, because a complete month is easier to judge.
- Starting balances and adjustments imported from YNAB are not income.
- Money that came back from an account left out of the import counts as money in.
- Targets for categories without spending every month are left out of the comparison.
- A yearly payment can appear as a point worth a look, described as a single purchase.

## Left to the builder

- Route names, the shape of the page's data, and how components split.
- Exact wording and chart scales, within `DESIGN.md` and the `unslopping-ui` skill.
