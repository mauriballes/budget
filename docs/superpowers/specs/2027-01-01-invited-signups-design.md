# Invited signups

Status: approved by Mauricio on 2027-01-01.

## Why

An owner wants to share a budget with someone who has no account yet. Today that is always refused, even while signups are open, and the error does not say what to do next.

## Behavior

`REGISTRATION_DISABLED` decides what happens when an owner invites an email:

| Invited email | Signups closed | Signups open |
|---|---|---|
| Approved account | Link, as today | Link, as today |
| No account | Refused | Link that can create the account |
| Pending account | Refused | Refused |
| Rejected account | Refused, as today | Refused, as today |

- No account, signups closed: "No account uses maria@example.com, and signups are closed. An administrator has to open them before you can invite this person."
- Pending account: "The account maria@example.com is waiting for admin approval. Invite them again once they are approved."
- When the invited email has no account, the link asks the person to choose a password. The email is fixed. The button says "Create account and ask for approval".
- That creates a pending account, adds it to the budget with the chosen access, and uses up the link, all or nothing. The person is not signed in. They see: "Account created. You can open the budget after an admin approves you."
- After approval, their first sign-in opens the shared budget.
- Until then, the owner sees them under "People with access" as "waiting for admin approval", and can remove them. If the admin rejects the account, the owner sees "account rejected". A pending or rejected account cannot open anything.
- The server checks the signup setting again when the link is used. If signups closed in the meantime, the page says so and creates nothing. The link works again if they reopen before it expires.
- If the person registers on the login page before using the link, the link works for them once they are approved.
- An invitation never creates an admin, not even for `ADMIN_EMAIL`.

## Approaches

1. **Follow the signup setting, and keep admin approval (picked by Mauricio).** Small, and closed signups still block every new account. Letting one person in means opening signups for everyone for a while; strangers who register then still need approval.
2. **The admin approves each invitation, even with signups closed.** Nobody has to reopen signups, but it needs a request list in Admin and breaks the rule that closed signups block every new account.

## Non-goals

- Sending email, or notifying the admin or the invited person.
- Changing the signup setting from the app. It stays an environment variable.
- Showing in Admin who invited a pending account.

## What changes

- The invite check, the join page and its handler, and the people list in Settings. No migration, and no `/v1` change.
- Feature tests: each cell of the table, signups closing after the link is made, approval, rejection, and the admin email. The e2e sharing journey gains a new person who joins and is approved.
- ADR 0011, which today says an invitation never creates an account, and the sharing section of `docs/development.md`.
