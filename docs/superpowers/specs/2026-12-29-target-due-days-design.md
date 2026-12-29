# Due days for targets

Status: approved by Mauricio on 2026-12-29.

## Why

"Target met" says the money was set aside, not that the bill was paid. A due day should make a missed payment visible on the plan. Mauricio asked for due days and handed over the choice of approach; designing for missed payments is the author's call.

## Goals

- A category with a monthly target can have a due day from 1 to 31.
- The plan lists payments that are past due or due within 7 days and have no spending yet.
- The 23 due days saved from YNAB on 2026-12-04 are filled in after the deploy.

## Non-goals

- Email or push reminders. Weekly or yearly targets. Due days without a target. Matching a transaction to a specific bill.

## Anti-goals

- A due day never moves money or posts anything.
- The app never says "paid", because it only knows about recorded spending.

## Approaches

1. **Show the date only.** Smallest, but a funded and forgotten payment still looks fine.
2. **Infer it from spending (picked by the author).** No extra taps. In December 2026, 18 of the 23 categories had spending, and the other 5 were all past their day.
3. **A "mark as paid" button.** Exact, but it needs a stored state per month and one more tap per bill, for something the transaction already says.

## Behavior

- A due date is handled when the category's activity in that month is below zero. Any amount counts, because bills vary.
- In a shorter month, a day past the end means the last day.
- "Today" and months use America/La_Paz.
- The list at the top of the plan depends on today, not on the month being viewed. It covers the current month's past-due dates and everything through today + 7 days, including next month. It leaves out hidden categories, sorts by date, and disappears when empty.
- A category row shows "Due Dec 9". When the date has passed with no spending, it shows "Was due Dec 20, nothing spent yet".
- Clearing the target clears the due day.

## Known limits

- A past-due payment leaves the list when its month ends. Its row in that month still shows it.
- A payment recorded in the following month counts for the following month.
- Spending waiting in the Inbox does not count until it is confirmed.
- One small purchase in a category such as Mascotas counts as handled.

## What changes

- A new migration adds `categories.due_day INTEGER NOT NULL DEFAULT 0`, where 0 means none.
- `ledger.UpdateCategory` takes the due day and rejects values outside 0 to 31, and a due day without a target.
- `/v1` categories return `due_day`, and `PATCH /v1/categories/{id}` accepts it. `/v1/plan` categories also return `due_date`, the exact date in that month. Existing fields do not change.
- The plan page receives the due list from a ledger function scoped by `user_id`.
- Settings gets a "Due day" field next to "Monthly target".
- ADR 0004 records the spending rule.

## Tests

- Feature: day validation, month-end clamping, the 7-day edge, crossing into the next month, and another user's category.
- E2E: set a due day in Settings, see the payment on the plan, record spending, and see it leave the list.
