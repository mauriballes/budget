# 3. Jev suggests, the user decides

Status: accepted, 2026-12-02 (recorded from code comments)

## Context

Jev (TypeSafe) picks a category for a note or a typed payee. It is useful but unreliable, may be down, and must never move money.

## Decision

- **What Jev sees.** Only the requesting user's visible (not hidden) categories, and only those in the note's currency when it is known. Labels are `Name (CUR)`. As history, each category carries the user's most frequent payees on it, or the memo when a transaction has no payee (a confirmed note keeps its text there, ADR 2). History comes from that budget's transactions, never transfers, and only while the budget is shared with nobody (2027-01-01). A shared budget sends category names and the note, without history, so one member's note never sends another's spending to TypeSafe. Transactions don't record who entered them, so after the last member leaves, what they entered counts as the budget's history.
- **Ambiguous answers suggest nothing.** Two visible categories can share a name and currency. An answer naming either is ambiguous, so no category is suggested rather than guessing. The notes door and `POST /v1/suggest` share this lookup.
- **Jev runs without an amount.** "desayuno con queso y una coca" still gets a category; the user types the amount on confirm.
- **Currency.** A note that names its currency keeps it, even when its amount is unusable, so a category in another currency is never inferred for it; the user fixes only the amount. A note without a currency takes its account's currency, else the suggested category's currency as a best guess, which the user still confirms.
- **Failure is silence.** Jev down, unsure, or unconfigured yields no suggestion. Jev never writes.
- **In the UI, a suggestion only fills a field.** Only Jev's suggestion preselects a category when confirming a draft; otherwise the user must pick one. In the transaction form, Suggest fills the category from the payee and nothing saves until Save. A late answer is dropped if the payee or category changed meanwhile, or a save happened.
