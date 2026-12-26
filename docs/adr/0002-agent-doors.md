# 2. Agent doors: notes and MCP

Status: accepted, 2026-12-02 (recorded from code comments; the decisions date from phase 2 and 3)

## Context

Agents (Puck and others) report spending in lazy free text. The product rule is that nothing reaches the ledger without the user's confirm.

## Decision

- **One notes door.** `POST /v1/notes` and the MCP `add_note` tool share `actions.AddNote`: parse, ask Jev, save a draft. Neither posts to the ledger.
- **Agent token only.** `/v1/notes` and `/mcp` are bare routes behind the `AgentToken` middleware, so every call acts as the token's user and the session cookie alone is refused.
- **Two token permissions** (2026-12-26). `notes` opens `/v1/notes`, `/mcp`, and `GET /v1/me`; `full` also opens the ledger routes under `/v1`, so an agent can do what the web UI does. Until then every token had full access.
  - Tokens that existed before, and tokens created without a permission, are `notes`.
  - Tokens, users, and the password need the session cookie, so a leaked token cannot create another token or approve a user.
  - The server cannot tell whether the user agreed to a `full` token's write. Creating the token is the user's choice to trust that agent to ask first.
- **MCP shape.** `/mcp` is stateless Streamable HTTP: one JSON-RPC message per POST, tools only. Its tools only read balances or save drafts. Notifications and client responses get `202` and no body, as JSON-RPC requires. A tool's input problem comes back as an `isError` tool result, not a JSON-RPC error, so the agent can correct itself.
- **Tell the agent where the category stands.** A note's response is the draft plus, when Jev suggested a category, that category this month:
  - `available_after` is `available` minus the note's amount, `null` when the note has no amount.
  - `empty` is true when nothing is left: available (after this spend, when the amount is known) is zero or less.
  - `notice` is one sentence the agent can say back to the user as is.
- **A confirmed note keeps its text.** When the user confirms a draft without a memo, the draft's raw text becomes the memo, so the note stays readable in the register and Jev sees it as history next time (ADR 3).
- **Tokens are shown once.** `POST /v1/tokens` returns the plain token; the server stores only its hash and never shows it again.
