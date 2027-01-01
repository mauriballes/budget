# 16. PostHog for usage and errors

Status: accepted, 2027-01-01

## Context

Mauricio wants to see how the app is used and to hear about server errors without reading the container's logs. PostHog's setup wizard proposed a version that also sent each user's email and a copy of some logs.

## Decision

- **The server sends events, the browser sends nothing.** There is no PostHog script on the pages.
- **A person is a user ID.** PostHog also gets whether the user is the admin and their status, never their email. Look the ID up in the database when you need to know who it is.
- **Events carry IDs, currencies, months, and yes-or-no facts.** Never add amounts, names, payees, memos, or note text.
- **The web UI, `/v1`, and MCP report the same events**, so what an agent does counts too. `source` says whether an event came from the web or `/v1`; a note's event does not say which door it used.
- **Server errors go through Laravel's `LogHandler`.** Laravel replaces the default logger after it builds the services, so a handler installed there would never run. Only the `error` level is sent. The message goes as it is logged, which for a failed query includes its SQL with placeholders, not the values.
- **No log export.** Logs stay in the container.
- **PostHog can fail without affecting a request.** Events wait in memory and go out in the background. Stopping waits at most five seconds for them, then drops the rest.
- **Without `POSTHOG_PROJECT_TOKEN` nothing is sent**, as in development and tests.
