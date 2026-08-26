# Archive status

Users inspect whether the local SQLite archive opens and how many records it contains.

## Sub-features

- `status-json` returns stable structured counts.
- `status-plain` returns simple line-oriented counts.
- `status-seeded` exposes the complete synthetic archive shape.

## How to get to it (user POV)

- Run `gobankcli --json status` in a terminal.
- Run `gobankcli --plain status` in a terminal.

## Driving it with control-gobankcli

Preconditions:

- Launch and doctor pass for the run ID.
- `synthetic-fixture.json` reports three transactions.

- **JSON status.** Run `"$CONTROL" run <run-id> status-json json status`. Exit code `0`; the transcript reports `archive_open: true`, one institution, one connection, one account, three transactions, and one sync run.
- **Plain status.** Run `"$CONTROL" run <run-id> status-plain plain status`. Exit code `0`; the transcript contains the same counts as `key: value` lines.
- **Second read.** Run the count query in [Read-only query](read-only-query.md). It must return `3` without changing the later status counts.
- **Proof.** Retain `status-json.*`, `status-plain.*`, and the query evidence.

## Gotchas

- `status` opens and migrates the database. Use only the owned scratch database.
- Empty fresh state has valid zero counts but does not prove the seeded archive path.
- JSON proof does not verify plain output. Drive both entry points when their format matters.
