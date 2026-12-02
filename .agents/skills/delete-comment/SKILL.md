---
name: delete-comment
description: Sweeps code comments out of the budget repo. Categorises each comment as tautology, stale, excuse, or decision record, deletes it, files a GitHub issue for each excuse, moves decisions into docs/adr/, and lowers the lint:comments ratchet. Use when asked to delete comments, run /delete-comment, or when npm run lint:comments fails.
---

# Deleting comments

Comments are banned (`docs/adr/0001-no-code-comments.md`). `web/scripts/no-comments.mjs` finds them and `web/scripts/comment-baseline.json` is the ratchet: how many each file may still hold.

## 1. List

```bash
cd web
npm run lint:comments -- list        # path:line: text, plus the line count deleting them all would shed
npm run lint:comments -- json        # same, with ownLine and linesShed per comment
```

Consecutive `//` lines count as one comment. Generated code (`web/src/lib/components/ui/`, `internal/static/dist/`) and directives (`//go:embed`, `@ts-expect-error`, `svelte-ignore`, `/// <reference>`) are not comments here; leave them.

## 2. Categorise each comment

Read the code around it (and `git log -S'<text>'` when unsure) before deciding.

| Category | Test | Action |
|---|---|---|
| Tautology | The names, types, or a test already say it. | Delete. |
| Stale | It describes code that moved, changed, or never existed (scaffold boilerplate, wrong behavior). | Delete. Fix any doc or skill that repeats the wrong claim. |
| Excuse | It explains why a shortcut is fine: "keep in sync with…", "must never…", "because X refuses…", a guard that only works because a caller does something. | Delete, and file an issue that names the file, the hack, and the fix. |
| Decision record | It records a non-obvious product or design choice someone would otherwise undo. | Delete, and move the decision into `docs/adr/`. |

A comment that names a test's scenario is usually a tautology once the test name says it; rename the test if it does not.

## 3. Act

- **Decision records:** add to the ADR that already covers the topic (`ls docs/adr/`); start a new numbered ADR (`NNNN-topic.md`, Status, Context, Decision) only for a new topic. Write the decision, not the code's location.
- **Excuses:** ask the user before filing, then `gh issue create -R mauriballes/budget --title ... --body-file ...`. End the body with "Found while removing code comments (docs/adr/0001-no-code-comments.md)." Link the issue from the ADR when one mentions the hack.
- **Usage notes** (how to run a command): move them to `README.md` or a skill.
- Delete the comment line and, for an own-line comment, a blank line it leaves doubled. Run `gofmt -w` on Go files you touched; struct tags realign after a removed field comment.

## 4. Ratchet and verify

```bash
cd web && npm run lint:comments -- update   # lowers the baseline; refuses to raise any file
npm run lint:comments                        # must pass
cd .. && go vet ./... && go test ./...
cd web && npm run check && npm run build     # commit internal/static/dist if it changed
```

`check` fails both when a file gains comments and when it loses some without `update`, so every sweep locks in its progress. If you cannot finish the sweep, delete what you categorised, run `update`, and leave the rest in the baseline.

Report: counts per category, issues filed, ADRs touched, and lines shed.
