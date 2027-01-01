# 12. Backups

Status: accepted, 2027-01-01

## Context

The product spec said a copy of the SQLite file is enough. It isn't: the app runs SQLite in WAL mode, where recent writes sit in `budget.db-wal` until a checkpoint, so a copy of `budget.db` alone can miss them. Every deploy also migrates the live database, and some migrations drop columns the previous release needs.

## Decision

- **`app backup <path>` writes the copy with `VACUUM INTO`.** SQLite reads one consistent state, WAL included, while the app keeps serving. The command refuses a path that exists, so it can never replace the live database. The image has no shell or `sqlite3`, so the app has to do this itself.
- **`serve-migrated` backs up before it migrates**, to `backups/before-<first pending migration>.db` beside the database, only when a migration is pending. If the backup fails, nothing migrates and the new release does not serve.
- **One file per migration.** A retry replaces its own file, so a container that keeps restarting cannot fill the disk. Nothing deletes old files.
- **Rolling back a release that migrated means restoring that file.** The older binary may not run on the migrated database. Anything written after the deploy is lost.

## Consequences

These files are on the same disk as the database, so they cover a bad migration, not a lost server. Scheduled copies kept off Danma are still the host's job. A backup holds everything the database does, password hashes and erased budgets included, and is readable only by the app's user.
