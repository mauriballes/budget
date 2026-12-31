# 5. Passwords and sessions

Status: accepted, 2026-12-02 (recorded from code comments)

## Decision

- **Changing a password needs the session cookie and the current password.** An agent token alone cannot change it; a request carrying one is refused.
- **A change signs out every other session** and keeps the one that made it. Agent tokens keep working; they are revoked separately in Settings.
- **The `reset-password` command signs out all sessions.** It runs on the server, inside the container, and reads the new password from the first line of stdin. Usage is in `docs/development.md`.
