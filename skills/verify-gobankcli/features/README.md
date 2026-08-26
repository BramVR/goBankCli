# gobankcli verification map

This map covers the most important behavior available without provider access. It drives the compiled binary, not Go command handlers or tests.

## Baseline preconditions

- Run from the gobankcli repository root.
- Set `CONTROL=skills/verify-gobankcli/helpers/control-gobankcli`.
- Start with `"$CONTROL" launch <run-id>` and require `"$CONTROL" doctor <run-id>` to print `doctor: safe`.
- Use the task-owned config, SQLite database, binary, and home directory created under `${TMPDIR:-/tmp}/gobankcli-verify-<run-id>`.
- Use only the synthetic fixture recorded in `synthetic-fixture.json`.
- Keep provider credentials absent. Never call `institutions`, `connect`, `authorize`, `accounts`, or `sync` during this workflow.

## Driving conventions

- Drive commands with `"$CONTROL" run`. It starts every command in a fresh PTY.
- Give each action a new lowercase evidence ID.
- Prefer `json` for stable assertions, `plain` for shell-oriented output checks, and `human` for CSV stdout and failure messages.
- Use `--no-input` through the controller. A verification command must never prompt or block.
- Treat `query` and `sql` as separate entry points. One does not prove the alias.

## Proof and skip reporting

- Keep the action's command file, PTY transcript, and exit-code file together.
- Confirm stored data with a second CLI read.
- Copy file exports with `capture` before cleanup and confirm the same rows with `export --out -`.
- Record an unreachable route with its attempted command and unmet prerequisite.
- Provider-backed commands are intentionally unreachable in this synthetic workflow. Do not report them as verified.

## Features

- [Setup and diagnostics](setup-and-diagnostics.md) covers isolated initialization, versioned build identity, and credential-safe doctor output.
- [Archive status](archive-status.md) covers JSON and plain archive counts.
- [Read-only query](read-only-query.md) covers `query`, the `sql` alias, structured results, and write rejection.
- [CSV export](csv-export.md) covers date filtering, file output, stdout output, permissions, and durable proof.
