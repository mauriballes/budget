# 11. Sharing budgets

Status: accepted, 2026-12-31

## Context

The product spec left shared plans out. Mauricio now wants a user to share a budget with another user, to view or to edit, while public registration stays closed.

## Decision

- **Three levels of access.** The owner does everything. An editor does everything in the budget except rename it or manage who can open it: they share its inbox and can create their own agent token for it. A viewer reads it all, drafts included, and changes nothing.
- **The server refuses, the UI only hides.** `EditBudget` (web) and `APIEditBudget` (`/v1`, notes) refuse every write to a budget the user can only view, and the MCP `add_note` tool checks the same thing. Access is read on every request, so a change applies at once, to agent tokens too.
- **An invitation is a link the owner sends.** The app has no email. The link holds a random token, stored hashed and shown once. It works once, only for the invited email, for 7 days. Inviting the same email again replaces the old link.
- **Any owner can invite. Someone without an account can join only while signups are open, and waits for an admin.** `REGISTRATION_DISABLED` closes every way in: the owner is told signups are closed, and the setting is read again when a link is used, so a link made earlier creates nothing. An invited account starts pending, already a member, so the link cannot expire while the admin decides; a pending or rejected account cannot sign in. An invitation never creates an admin, not even for `ADMIN_EMAIL`. Pending and rejected accounts cannot be invited. The messages tell an owner whether an email has an account; accepted, because otherwise they would send a link that cannot work. The first version let an invitation create an approved account even with signups closed; the second refused anyone without an account. Mauricio picked this one on 2027-01-01 (`docs/superpowers/specs/2027-01-01-invited-signups-design.md`).
- **A user with no budget of their own who joins one opens the shared one.** A user with no budget at all gets "My budget" the next time they open the app.
- **Removing someone deletes their agent tokens for that budget.** Their other budgets and tokens stay. Members can leave by themselves.
