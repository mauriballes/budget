# 11. Sharing budgets

Status: accepted, 2026-12-31

## Context

The product spec left shared plans out. Mauricio now wants a user to share a budget with another user, to view or to edit, while public registration stays closed.

## Decision

- **Three levels of access.** The owner does everything. An editor does everything in the budget except rename it or manage who can open it: they share its inbox and can create their own agent token for it. A viewer reads it all, drafts included, and changes nothing.
- **The server refuses, the UI only hides.** `EditBudget` (web) and `APIEditBudget` (`/v1`, notes) refuse every write to a budget the user can only view, and the MCP `add_note` tool checks the same thing. Access is read on every request, so a change applies at once, to agent tokens too.
- **An invitation is a link the owner sends.** The app has no email. The link holds a random token, stored hashed and shown once. It works once, only for the invited email, for 7 days. Inviting the same email again replaces the old link.
- **An invitation can create an account, even with `REGISTRATION_DISABLED`**, picked by Mauricio. That account skips admin approval, because the owner vouched for it, and is never an admin. A pending or rejected account cannot get in through an invitation. Any user can invite from a budget they own, so closed registration limits who can walk in, not who members can bring; the admin sees every account under Users.
- **An invited user starts with only the shared budget**, so signing in opens it and not an empty one. A user with no budget at all gets "My budget" the next time they open the app.
- **Removing someone deletes their agent tokens for that budget.** Their other budgets and tokens stay. Members can leave by themselves.
