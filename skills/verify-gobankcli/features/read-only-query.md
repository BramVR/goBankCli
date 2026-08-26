# Read-only query

Users inspect the archive with one `SELECT` or `WITH` statement. The CLI rejects writes and multiple statements.

## Sub-features

- `query-list` returns ordered synthetic transaction rows through `query`.
- `sql-count` returns the transaction count through the `sql` alias.
- `query-write-guard` rejects a mutating statement with no stdout data.
- `query-stable` leaves archive counts unchanged after reads and rejected writes.

## How to get to it (user POV)

- Run `gobankcli --json query "select ..."` in a terminal.
- Run `gobankcli --json sql "select ..."` in a terminal.

## Driving it with control-gobankcli

Preconditions:

- Launch and doctor pass for the run ID.
- Status reports three synthetic transactions.

- **List transactions.** Run `"$CONTROL" run <run-id> query-list json query "select booking_date, amount, description from transactions order by booking_date"`. Exit code `0`; JSON columns match the selection and rows include `Synthetic groceries`, `Synthetic salary`, and `Synthetic transit pass` in date order.
- **Drive the alias.** Run `"$CONTROL" run <run-id> sql-count json sql "select count(*) as transaction_count from transactions"`. Exit code `0`; the one returned value is `3`.
- **Reject a write.** Run `"$CONTROL" run <run-id> query-write-guard human query "delete from transactions"`. Require exit code `1` and the error `only read-only select queries are allowed`.
- **Confirm unchanged state.** Use a new evidence ID to run `status` again. It must still report three transactions.
- **Proof.** Retain all command, transcript, and exit-code files. A rejected action needs its command and nonzero exit code as well as the error text.

## Gotchas

- A successful `query` invocation does not verify the `sql` alias.
- Shell quoting is part of the user path. Pass the complete SQL string as one argument.
- SQLite access outside the CLI does not prove command validation or output formatting.
- Never try a write against a shared or real archive, even when testing rejection.
