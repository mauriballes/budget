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
- **No deleting yet.** A budget can be created and renamed. Deleting one would erase its history, and nobody has asked for it.
- `import-ynab` fills the user's own first budget, never one shared with them.
