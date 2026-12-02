# 4. Ledger rules beyond the spec

Status: accepted, 2026-12-02 (recorded from code comments)

The product spec and `AGENTS.md` hold the core rules (minor units, no currency mixing, user scoping). These are the finer decisions the code relies on.

## Transactions

- `Store.InTx` runs a function on a `Store` bound to one database transaction and commits only if it returns nil. Called inside another `InTx`, it joins the outer transaction instead of nesting.
- The SQLite pool has one connection, so code inside `InTx` must run every query through the bound transaction. Nothing enforces this yet: https://github.com/mauriballes/budget/issues/3.
- `Cover` writes both assignment rows in one database transaction.

## Money in and out of Ready to Assign

- Transaction amounts are signed: positive is inflow, negative outflow. `category_id` null means Ready to Assign.
- An account's starting balance, a reconcile difference, and an uncategorised inflow land in that currency's Ready to Assign. A reconcile ("this account is actually X") posts an adjustment, never to a category.
- `assign` moves money from Ready to Assign into a category; a negative amount takes it back.
- Covering an overspend from Ready to Assign is `POST /v1/assign` into the overspent category; covering from another category is `POST /v1/cover`. The confirm response carries `ready_to_assign` in the category's currency for this choice.
- Amounts typed with a lone comma followed by one or two digits ("40,50") read the comma as the decimal mark.

## Accounts

- Like YNAB, only an account with a zero balance can close; closing never moves money. The balance check is part of the `UPDATE`, so a transaction landing in between cannot leave a closed account holding money. Reopening always works.
- A closed account leaves the pickers. In the sidebar it sits greyed at the bottom of its currency, outside that currency's total.

## Categories

- A category's currency is fixed for good. Renaming or moving it to another group keeps its money and transactions in that currency.
- Hiding only changes what is shown and offered; the category's money and history stay. A hidden category still shows on the plan while it holds money or is overspent, and only then is it offered as a cover source.

## Confirm

- The UI's "after this spend" figure is a preview. The server recomputes on confirm.
- Confirm is all or nothing: posting the spend, marking the draft posted, and the optional cover run in one database transaction, and the date must be `YYYY-MM-DD`. A cover that fails leaves the draft in the inbox and posts nothing.
