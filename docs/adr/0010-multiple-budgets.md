# 10. Multiple budgets per user

Status: accepted, 2026-12-31

## Context

The product spec gave each user one plan and left more for later. Mauricio wants a user to keep several budgets, and to share them.

## Decision

- **A budget owns the ledger.** Accounts, category groups, categories, transactions, assignments, and drafts carry `budget_id` and no longer carry `user_id`. `budgets.user_id` is the only record of who owns them, so sharing a budget (ADR 11) does not touch its rows. Ledger functions take `ctx`, then `budgetID`; only `internal/ledger/budgets.go` and `sharing.go` take `userID`, and they decide whether a user may open a budget.
- **Every user has a budget.** A user who opens the app without one gets "My budget". The migration gave each existing user one and moved all their rows into it. It drops the old columns, so an older binary cannot run on a migrated database.
- **The session remembers the open budget.** Phone and laptop can each have a different one open. A session with no budget, or one the user can't open, gets the user's first.
- **A page can only write to the budget it shows.** Every Inertia visit sends the page's budget in `X-Budget`. When another tab has switched budgets, a write from the old page saves nothing and reloads into the open budget with a message. Without this, a new account or group typed in the old tab would land in the wrong budget.
- **An agent token belongs to one budget**, the one open when it was created, so switching budgets in the browser never moves an agent's notes. `/v1` with a cookie uses the session's open budget; with a token, the token's.
- **The owner can delete a budget and restore it for 30 days.** Deleting, from Settings, takes typing its name; the server checks the name too. It only sets `budgets.deleted_at`: everything that opens a budget, an agent token, or an invitation skips a deleted one, so it is gone at once for members and agents as well. Whoever had it open lands on their first budget, or on a new "My budget" when they have none left. Only the owner sees it in Settings and can restore it, with its members and agent tokens. The first version had no deleting; Mauricio asked for it, and for the trash, the same day.
- **The server erases a deleted budget after 30 days**, in one transaction with all its rows. An hourly tick in the server process does it, so nothing on Danma has to be scheduled. After that only a database backup brings it back.
- **A budget id is never used twice.** A new budget's id is the time in milliseconds, or one more than the highest id if that is larger. SQLite would otherwise give a new budget the id of the last erased one, and an old tab's `X-Budget` would then match a budget it never showed. `AUTOINCREMENT` does the same, but needs a rebuild of a table that nine others reference.
- `import-ynab` fills the user's own first budget, never one shared with them.
