# 14. Reflect

Status: accepted, 2027-01-01

## Context

Plan shows one month. Mauricio wants to understand his money flow across months: what comes in, where it goes, what changed, and whether his targets fit. The screens and every threshold are in `docs/superpowers/specs/2027-01-01-reflect-design.md`.

## Decision

- **Calculated when the page opens.** Saved monthly summaries would need an update for every edit to an old transaction. The page reads at most six months.
- **No chart library.** The page has bars and one line, drawn with its own markup.
- **Transactions count as they were recorded.** Money exchanged between BOB and USD gets no special treatment. Mauricio chose this after seeing a version that separated it.
- **Starting balances and corrections are not income.** The app marks its own starting balances with a memo. The YNAB import leaves YNAB's payee and no memo, and stores YNAB's positive balance adjustments as inflows, so Reflect also recognizes those payees. Renaming one of them makes it count as income.
- **Everything else without a category is an adjustment,** so money in, spending, starting balances, and adjustments always add up to the change in the accounts.
- **Usual is a median of three months,** so one unusual month does not move it.
- **A currency's first month is shown but never compared,** because it may have started halfway.
- **The current month is compared through the same day,** and its points worth a look wait until it ends. Otherwise every month would begin by looking cheap.
- **Targets compare only categories with spending in all three months.** A target that saves for a yearly payment would otherwise always look too high.
- **No Sankey diagram.** The ledger does not record which income paid for which purchase.
- **The points come from fixed rules.** No language model reads the ledger for them.
