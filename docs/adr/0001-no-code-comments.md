# 1. No code comments

Status: accepted, 2026-12-02

## Context

Comments in this repository drifted into four kinds: tautologies that repeat the code, stale notes about code that had moved, excuses that let a hack stand ("keep in sync with…", "must never use…"), and real decisions. Only the last kind is worth keeping, and a comment is a poor home for it: it sits next to one call site, goes stale silently, and invites the next agent to add another excuse instead of fixing the code.

## Decision

Source code carries no comments. Knowledge goes where it stays true:

- What the code does: names, types, and tests.
- Why it is that way: an ADR in `docs/adr/`.
- A shortcut that should be fixed: a GitHub issue, not a comment beside it.
- How to run something: `README.md`, a skill, or the command's usage text.

`web/scripts/no-comments.mjs` enforces this for `.go`, `.ts`, `.js`, `.mjs`, `.svelte`, and `.css` files, in CI and on deploy (`npm run lint:comments`). It ratchets: `web/scripts/comment-baseline.json` lists how many comments each file may still have. A file over its count fails; a file under its count also fails until the baseline is lowered with `npm run lint:comments -- update`, which refuses to raise any count.

Not counted: generated code (`web/src/lib/components/ui/`, `internal/static/dist/`) and tool directives that change behavior (`//go:embed`, `//go:build`, `/// <reference>`, `@ts-expect-error`, `svelte-ignore`).

The `delete-comment` skill in `.agents/skills/` repeats the cleanup: categorise each remaining comment, delete it, file issues for excuses, and move decisions here.

## Consequences

Reading why code is shaped a certain way means reading `docs/adr/`. An agent that wants to explain a workaround has to fix it or file an issue. The first sweep (this ADR) deleted 218 comments (291 lines) and moved the decisions into ADRs 2 to 7.
