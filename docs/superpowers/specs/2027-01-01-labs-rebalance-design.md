# Labs: Rebalance

Status: approved by Mauricio on 2027-01-01.

## Why

After a busy week several categories are overspent at once. The plan page shows the total, but each category is fixed in its own dialog, and no screen shows what all the moves do together. Mauricio wants to move the money himself and see the combined result first.

## Goals

- Try several money moves for one month together, and see Ready to Assign and the overspent total change while typing.
- Save them all with one button, or drop them all.
- Turn it on and off in Settings under Labs, like the year plan.

## Non-goals

- Suggesting which category should give money.
- Saving a draft for later, several drafts, or a history of past rebalances.
- Moving money between BOB and USD.
- Simulating a purchase. To prepare for one, add its category and bring in what is missing. The page does not say whether something is affordable.
- `/v1` routes or MCP tools.

## Anti-goals

- No money moves before the user presses Apply.
- Apply never saves only some of the moves.
- Apply never saves moves planned on balances that have since changed.

## Approaches

1. **A page that keeps the draft in the browser and applies it at once (picked by Mauricio).** No new tables, and removing the experiment leaves ordinary assignments behind. Leaving the page loses the draft.
2. **The same page, without Apply.** Keeps the Labs rule as it was, but the user has to plan eight moves and then repeat them by hand.
3. **Selecting several categories on the plan page.** No new page, but it changes the screen used every day before the idea has proved itself.

## What the user sees

With the switch on, "Rebalance" appears in the sidebar, and on phones in the menu sheet. The page follows the month in the header. It has one tab per currency. The amounts here are examples:

```text
Ready to Assign  2,000.00 → 950.00     Overspent  1,050.00 → 0.00

Overspent                                             [Fill all]
Eating out    needs 650.00   from [Ready to Assign]   [650.00]
Gifts         needs 400.00   from [Ready to Assign]   [400.00]

Targets and goals                                     [Fill all]
Gas           needs 300.00   from [Ready to Assign]   [      ]

[Add a category]

2 moves                          [Discard] [Apply 2 moves]
```

- Amounts start empty. "Fill" enters what one category needs, and "Fill all" does it for the empty lines of a section.
- The source starts as Ready to Assign. When that is zero or less, the source starts empty and the user picks one.
- "Add source" gives a category a second line, so two places can pay for one need.
- "Add a category" lists any other category of the currency.
- A section under the lines shows each category that gives money: its balance before and after, and whether it ends up short of its target or takes money from its goal.
- Ready to Assign and the overspent total stay visible while the lines scroll.
- With nothing to fix, the page says so and still offers "Add a category".
- Someone who can only view the budget can try moves. Apply is not shown.
- The header hides its own Ready to Assign here, because the page shows it before and after.

## Rules

- A category needs the largest of what it is overspent, what its target is missing this month, and what its dated goal needs this month. That is the rule of the plan's move dialog. The three are never added up, and the category appears once, under Overspent when it is overspent.
- Hidden categories appear when they are overspent, and as a source when they hold money. Their targets and goals do not count.
- When Ready to Assign is negative it appears as a need too, and categories can give money back to it.
- Totals count the net effect of every line. A category that gives more than it has becomes overspent and raises the overspent total.
- A move may leave its source negative, as in Cover and Move money. The page shows it in red and does not block it.
- A line without an amount is ignored. A line with an amount and no source, or with an amount that cannot be read, blocks Apply and says which category it is.
- Changing the month or leaving the page drops the draft. Switching currency keeps each tab's lines, and Apply saves only the open tab.

### Apply

- The page receives a fingerprint of the numbers it was drawn from: Ready to Assign, and every category's balance, assigned amount, target, and goal, for that month and currency. Apply sends it back.
- In one database transaction the server computes the fingerprint again, checks every move, and saves them all with `Assign` and `Cover`. Any failure saves nothing.
- If the fingerprint differs, nothing is saved. The page loads the new balances, keeps the lines, and asks the user to review them. This also stops a double tap from moving the money twice.
- The server checks that amounts are above zero, both ends differ, and every category belongs to this budget and to the currency of the tab.
- Afterwards the page shows the new balances, and a toast says how many moves were saved. There is no undo; the moves are ordinary assignments and can be moved back.

## What changes

- A migration adds `users.labs_rebalance`, off by default. There are no other tables.
- `internal/ledger` gets the function that applies a list of moves, and the fingerprint. Both are scoped by `budget_id`.
- Web routes `GET /rebalance` and `POST /rebalance`, which answer 404 while the switch is off. The write goes behind `EditBudget` and into the viewer test's route list.
- `PUT /settings/labs` changes only the switch it is sent, so turning one experiment on does not turn the other off.
- ADR 0013 gets one exception: an experiment may write to the ledger when the user presses a button that lists what it will do, and only through the core ledger functions, so removing it leaves a correct budget.
- `AGENTS.md`, `DESIGN.md`, and `resources/js/AGENTS.md` get the changed Labs rule, the new icon, and the new page.

## Tests

- Feature: several moves from Ready to Assign and from a category land together, and every balance matches. One bad move saves nothing.
- Feature: after a new transaction, an edited one, or a changed target, Apply saves nothing. Sending the same request twice moves the money once.
- Feature: a category of the other currency or of another budget is refused, a viewer cannot apply, and the switch off means not found.
- Feature: each Labs switch keeps the other's value.
- E2E, computer and phone: turn it on, fill every overspent category, change one source, apply, and see the plan page with nothing overspent.

## Deciding its future

After a month, ask Mauricio whether he used it to fix several categories at once. If yes, it joins the core, probably as a button beside the plan's overspent total. If he keeps using the plan's own dialog, it is deleted.

## Calls made while writing this (correct if wrong)

- Amounts start empty instead of filled, so a category the user skipped is never changed.
- There is no "best source" suggestion. Which category gives money is the user's choice.
- The month can be a past one, because the plan page already allows that. The Apply button names the month when it is not the current one.
- Astra and Neon reviewed the idea. The single need per category, the fingerprint, and split sources come from that review.
