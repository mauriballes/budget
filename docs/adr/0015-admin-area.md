# 15. Admin area

Status: accepted, 2027-01-01

## Context

The list of users sat inside the budget app, under the budget switcher and Ready to Assign. Managing the platform is a different job from budgeting, and only Mauricio does it. The admin flag was also saved when an account registered, so changing `ADMIN_EMAIL` later did nothing, and whoever registered that email first became admin without proving they owned it.

## Decision

- **`/admin` is its own area in the same app**, with its own layout and the same sign-in. A section in Settings would still mix the two jobs, and a separate app is one more thing to deploy for a few users.
- **`ADMIN_EMAIL` is the only source, checked on every request.** Changing it and restarting moves the role. Empty means nobody is admin. `users.is_admin` stays in the database unused, because the previous release needs it for a rollback.
- **Registering never grants anything.** `set-up-admin` runs on the server, sets the password, and makes the account active. It always sets the password, because a stranger may have registered the email first.
- **Everyone else gets a 404**, on `/admin` and `/v1/admin`. A guest is still sent to sign in, so the admin's expired session leads somewhere useful. An agent token still gets the 403 it gets on every session-only route.
- **The admin area loads no budget.** Platform admin gives no access to other people's balances, transactions, notes, or categories. Sharing remains the only way to see another person's budget.
- **Suspended is a status of its own**, so the sign-in message can say what happened. Suspending stops the account's sessions and agent tokens, and restoring lets them work again. Budgets it shared stay open to their members.
- **The admin cannot change their own access**, which would lock them out.
- **No history of admin decisions** while there is one admin.
