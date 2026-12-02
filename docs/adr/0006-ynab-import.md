# 6. YNAB import

Status: accepted, 2026-12-02 (recorded from code comments; see also `docs/superpowers/specs/2026-11-23-phase-3-design.md`)

## Decision

- **Server command, token from the environment.** `app import-ynab` reads the token only from `YNAB_PAT`, so it stays out of shell history and `ps`. YNAB allows 200 requests per hour; an import needs one per plan plus one to list plans.
- **All or nothing, verified.** `ynab.Import` writes at most one plan per currency (BOB or USD) into an empty user's ledger in one transaction, then compares every on-budget account balance, every category's available in every YNAB month up to the current one, and Ready to Assign with YNAB. Any difference, error, or `--dry-run` rolls everything back. The current month is decided in America/La_Paz. If YNAB sent no data for the current month, there is nothing to check Ready to Assign against, so the import refuses.
- **Overspending differs from YNAB.** YNAB resets an overspent category to zero the next month and takes the overspend out of Ready to Assign. Here an overspend stays until covered, so a finished month's overspend becomes an assignment in the month after it. An overspend in the current month stays red with no catch-up. Months after the current one are not compared, because YNAB already shows them with this month's overspends reset.
- **Accounts.** Only on-budget accounts are imported; a transfer to an off-budget account is a plain transaction. Closed accounts are closed last, because closing needs a zero balance. Credit card accounts abort the import, and YNAB's own "Internal Master Category" and "Credit Card Payments" groups are skipped.
- **Transactions.** YNAB's two rows of a transfer between on-budget accounts become one `Transfer`, and each side keeps its own row's memo (`TransferMemos`). Money taken straight out of Ready to Assign becomes an `adjustment`. Milliunits (1000 is one unit) become minor units; an amount that is not a whole cent aborts.

## Worked example

`internal/ynab/testdata/plan.json` covers Jan to Mar 2026, imported on 2026-03-15 (March is current). The test's expected values come from it by hand:

- Bank: +1000.00 −300.00 +20.00 −50.00 −100.00 (coop) −50.00 (RTA) −4000.00 −300.00 = 2250.00
- Food overspends February by 2800.00, so March gets a 2800.00 catch-up.
- Rent overspends March (current) by 300.00: stays red, no catch-up.
- Ready to Assign = 1000.00 − 50.00 − assigned 4600.00 − catch-up 2800.00 = 2550.00.
