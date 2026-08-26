# CSV export

Users export normalized transactions to a private CSV file or stream the same CSV to stdout.

## Sub-features

- `export-file` writes date-filtered rows to an explicit task-owned path.
- `export-private` creates the CSV with mode `0600`.
- `export-stdout` streams CSV without mixing a human report into stdout.
- `export-durable` retains the CSV, hash, size, mode, action transcript, and second view after scratch cleanup.

## How to get to it (user POV)

- Run `gobankcli --json export --from <date> --to <date> --out <file>` in a terminal.
- Run `gobankcli export --from <date> --to <date> --out -` to stream CSV to stdout.
- Run `gobankcli export` to use the configured default file. This map uses an explicit path so ownership stays obvious.

## Driving it with control-gobankcli

Preconditions:

- Launch and doctor pass for the run ID.
- Status and query show three July 2026 synthetic transactions.

- **Resolve state.** Run `STATE="$("$CONTROL" path <run-id> state)"` and set `EXPORT_PATH="$STATE/exports/july-2026.csv"`.
- **Write CSV.** Run `"$CONTROL" run <run-id> export-file json export --from 2026-07-01 --to 2026-07-31 --out "$EXPORT_PATH"`. Exit code `0`; the report names the explicit path and reports three rows.
- **Retain the side effect.** Run `"$CONTROL" capture <run-id> export-july "$EXPORT_PATH"`. The evidence directory receives the CSV plus SHA-256 and stat files. The stat file reports `-rw-------`.
- **Second user-facing view.** Run `"$CONTROL" run <run-id> export-stdout human export --from 2026-07-01 --to 2026-07-31 --out -`. Exit code `0`; stdout has the CSV header and the same three descriptions, with no `rows:` report mixed into the CSV.
- **Proof.** Compare the captured CSV rows with `export-stdout.typescript`, then retain both through cleanup.

## Gotchas

- JSON or plain mode cannot be combined with `--out -`. Use human mode for stdout CSV.
- Never point `--out` at the archive, its WAL or SHM sidecars, a symlink, or a path outside task state.
- The export file lives in scratch state until `capture` copies it. Cleanup removes the scratch copy.
- A three-row report alone does not prove CSV content. Inspect the captured file and the stdout view.
