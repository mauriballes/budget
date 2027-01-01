# 4. Ledger rules beyond the spec

Status: accepted, 2026-12-02 (recorded from code comments)

The product spec and `AGENTS.md` hold the core rules (minor units, no currency mixing, user scoping). These are the finer decisions the code relies on.

## Transactions

- Ledger functions take `ctx` and run every query on `db.From(ctx)`. Multi-row writes wrap their work in `db.Transaction(ctx, func(ctx) …)` (or `db.TransactionValue`); queries made with the inner `ctx` join that transaction, and a nested call becomes a savepoint.
- The SQLite pool has one connection, so code inside a transaction must use the inner `ctx`, never the outer request. Shadowing the name `ctx` in the callback keeps that easy; nothing else enforces it (https://github.com/mauriballes/budget/issues/3).
- `Cover` writes both assignment rows in one database transaction.
- Every date the ledger stores is a real `YYYY-MM-DD` day; an empty one means today in La Paz. Months compare dates as text, so any other value would move an account's balance without showing in any month's activity.

## Money in and out of Ready to Assign

- Transaction amounts are signed: positive is inflow, negative outflow. `category_id` null means Ready to Assign.
- An account's starting balance, a reconcile difference, and an uncategorised inflow land in that currency's Ready to Assign. A reconcile ("this account is actually X") posts an adjustment, never to a category.
- `assign` moves money from Ready to Assign into a category; a negative amount takes it back.
- Covering an overspend from Ready to Assign is `POST /v1/assign` into the overspent category; covering from another category is `POST /v1/cover`. The confirm response carries `ready_to_assign` in the category's currency for this choice.
- A reconcile reads the balance and posts the difference in one database transaction, so two at once adjust only once.
- Amounts typed with a lone comma followed by one or two digits ("40,50") read the comma as the decimal mark.

## Accounts

- Like YNAB, only an account with a zero balance can close; closing never moves money. The balance check is part of the `UPDATE`, so a transaction landing in between cannot leave a closed account holding money. Reopening always works. Every write to a closed account is refused, in the ledger and in the same database transaction (2027-01-01): new and edited transactions, both sides of a transfer, reconciling, and confirming a draft.
- A closed account leaves the pickers. In the sidebar it sits greyed at the bottom of its currency, outside that currency's total.

## Categories

- A category's currency is fixed for good. Renaming or moving it to another group keeps its money and transactions in that currency.
- Hiding only changes what is shown and offered; the category's money and history stay. A hidden category still shows on the plan while it holds money or is overspent, and only then is it offered as a cover source.
- A monthly target is a fixed amount to assign every month (2026-12-26). What is missing is the target minus what was assigned that month; money carried over does not count toward it. `0` means no target. A target never moves money: the user presses Assign on the plan.
- A target is one value per category, not one per month, so changing it also changes what past months show as missing.
- A category with a monthly target can have a due day, 1 to 31 (2026-12-29). `0` means none, and clearing the target clears it. In a shorter month, a day past the end means the last day.
- A due day is met when the month's target is fully assigned, whether or not the money was spent (2026-12-29). Some categories hold money to spend later, so the user's duty is to have it set aside in time. Requiring spending in the due month was tried first and rejected: it flagged fully funded categories as past due.
- The plan's due list follows today, not the month being viewed: this month's past-due targets that still need money, and those due through the next 7 days even when that crosses into next month.
- A category can have a savings goal instead of a monthly target: a total amount and an optional date (2026-12-30). It has one or the other, never both.
- A goal counts the money put in, picked by Mauricio over counting the money still there, so spending on a trip or paying a debt in parts never sets it back. Money available when the goal is set counts too, and taking money back out of the category lowers it. To do this the category keeps its activity, and what that month had already been assigned, from the moment the goal was set. Changing the goal's amount or date keeps that starting point; clearing the goal drops it.
- With a date, each month's share is what was left when the month began, divided by the months through the goal's month, rounded up to a whole boliviano or dollar. A skipped month raises the later shares and extra money lowers them. After the goal's month, everything left is needed. Without a date nothing is asked for each month.
- Months before the goal was set do not show it. Goals do not appear in the plan's due list.
- The plan's overspent total adds up every category with a negative available in the selected month, one total per currency. Money left in other categories does not reduce it, and hidden categories count.

## Confirm

- The UI's "after this spend" figure is a preview. The server recomputes on confirm.
- Confirm is all or nothing: posting the spend, marking the draft posted, and the optional cover run in one database transaction, and the date must be `YYYY-MM-DD`. A cover that fails leaves the draft in the inbox and posts nothing.

## Amounts in notes

- The number next to a currency (`bs`, `bob`, `usd`, `usdt`, `$`, `$us`) is the amount; without one, the note's only number is (2027-01-01). When more than one number fits, the draft has no amount and says why, because a prefilled wrong amount is easy to confirm on a phone.
- A separator followed by three digits groups thousands, since money has at most two decimals: `2,500` and `2.500` are both 2500.00.
- A currency must be a word of its own, so "subscriptions" does not mean `bs`.
