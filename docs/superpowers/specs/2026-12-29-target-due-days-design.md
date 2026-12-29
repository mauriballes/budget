# Due days for targets

Status: approved by Mauricio on 2026-12-29.

## Why

Mauricio's duty is to have the money available by the due day. He may spend it later, so a due day is about setting money aside in time, not about recording a payment.

## Goals

- A category with a monthly target can have a due day from 1 to 31.
- The plan lists payments that are past due or due within 7 days and still need money.
- The 23 due days saved from YNAB on 2026-12-04 are filled in after the deploy.

## Non-goals

- Email or push reminders. Weekly or yearly targets. Due days without a target. Matching a transaction to a specific bill.

## Anti-goals

- A due day never moves money or posts anything.
- The app never says "paid", because a due day only tracks assigned money.

## Approaches

1. **Show the date only.** Smallest, but nothing stands out when money is missing.
2. **Infer it from spending.** Built first and rejected by Mauricio after using it: four fully funded categories showed as past due.
3. **A "mark as paid" button.** Exact, but it needs a stored state per month and one more tap per bill, for something the assignment already says.
4. **Use the assigned money (picked by Mauricio).** The due day is met when the month's target is.

## Behavior

- A due date is met when the amount assigned in that month reaches the target. Spending does not matter, and money carried over does not count, the same as for the target itself.
- In a shorter month, a day past the end means the last day.
- "Today" and months use America/La_Paz.
- The list at the top of the plan depends on today, not on the month being viewed. It covers the current month's past-due dates and everything through today + 7 days, including next month. It leaves out hidden categories, sorts by date, shows the amount still missing, and disappears when empty.
- A category row shows "Due Dec 9". When the date has passed and money is missing, it shows "Was due Dec 20, still needs money".
- Clearing the target clears the due day.

## Known limits

- A past-due target leaves the list when its month ends. Its row in that month still shows it.
- A funded payment that was never made does not stand out.

## What changes

- A new migration adds `categories.due_day INTEGER NOT NULL DEFAULT 0`, where 0 means none.
- `ledger.UpdateCategory` takes the due day and rejects values outside 0 to 31, and a due day without a target.
- `/v1` categories return `due_day`, and `PATCH /v1/categories/{id}` accepts it. `/v1/plan` categories also return `due_date`, the exact date in that month. Existing fields do not change.
- The plan page receives the due list from a ledger function scoped by `user_id`.
- Settings gets a "Due day" field next to "Monthly target".
- ADR 0004 records the rule.

## Tests

- Feature: day validation, month-end clamping, the 7-day edge, crossing into the next month, and another user's category.
- E2E: set a due day in Settings, see the missing amount on the plan, assign it, and see it leave the list.
