# 7. Web UI and e2e choices

Status: accepted, 2026-12-02 (recorded from code comments)

`resources/js/AGENTS.md` holds the UI rules. These are the product and layout decisions behind specific screens.

## Phone first for the daily loop

- The daily loop (inbox, confirm, cover) happens on a phone. A bottom tab bar on phones holds the daily pages; the menu sheet keeps the rest. Reflect took the place of Settings in it (2027-01-01), because settings rarely change.
- Phones hide the plan's Assigned and Activity columns and show them under the category name instead.
- On short phones the date picker's calendar scrolls inside the space left on screen.

## Screens

- **Plan view state is per browser**, in `localStorage` (`budget.planView`), not per user on the server: which groups are folded, and whether hidden categories show. A folded group still shows its totals, one per currency.
- **Cover panel**: Ready to Assign first, then categories with the most available. No source is preselected; the user picks one.
- **Moving money on the plan** (2026-12-26): clicking an Available amount opens a dialog. A category with money starts on moving it out, prefilled with all of it; one without starts on bringing money in, prefilled with the overspend or what its target or goal still needs this month, whichever is larger. Ready to Assign is always the first choice. Moving more than a category has is allowed, as in Cover, and the preview shows the result in red.
- **Account register**: newest first; within a day, the latest entered on top. The starting balance is last.
- **Accounts page**: adding an account is rare, so the form starts open only when there are no accounts yet.
- **Dates** are calendar dates kept as `YYYY-MM-DD` strings with no time of day, so nothing shifts across time zones.
- **One look across screens** (2026-12-30): dates read "Dec 30, 2026" everywhere, through `fullDayLabel`; the plan drops the year on due days. Badges mark only exceptions (Hidden, Closed, Suggested), so currency, permission, and user status are plain text. An action whose result is already on screen, such as hiding a category, shows no toast.
- **Account register on phones** (2026-12-30): the category sits under the payee, as on the plan, so the amount is never off screen.

## e2e

- Setup goes through `/v1` (fast, exact) on the page's own cookies and XSRF token, so API setup and the UI share one session; the step under test goes through the UI.
- Every test makes its own users, so tests never share ledger state.
- The `phone` project (Pixel 7) runs only tests tagged `@phone`: the daily loop.
