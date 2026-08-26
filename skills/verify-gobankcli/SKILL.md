---
name: verify-gobankcli
description: "Build and drive the gobankcli CLI offline with synthetic local data. Use for user-facing command verification and durable terminal proof."
---

# Verify gobankcli

Verify the compiled `gobankcli` binary through its real terminal interface. Work from the repository root. The helper builds outside the worktree, gives every command a fresh PTY, and retains transcripts under `.verification/verify-gobankcli/<run-id>`.

This workflow is local-only. It clears the process environment and allowlists `init`, `doctor`, `status`, `query`, `sql`, and `export`. Never add `institutions`, `connect`, `authorize`, `accounts`, or `sync` to that allowlist. Those commands cross the provider boundary.

Read [features/README.md](features/README.md), then read the feature file for the command you need to prove.

## Launch

Use lowercase letters, digits, and hyphens in the run ID. `launch` refuses an existing state or evidence directory. It builds the CLI and fixture seeder once, records the binary SHA-256, runs `init --force` through a PTY, and seeds one institution, one connection, one account, three transactions, and one sync run through `internal/store`.

```bash
CONTROL=skills/verify-gobankcli/helpers/control-gobankcli
RUN_ID="verify-$(date -u +%Y%m%dt%H%M%Sz)-$$"
"$CONTROL" launch "$RUN_ID"
```

Scratch state lives at `${TMPDIR:-/tmp}/gobankcli-verify-$RUN_ID`. The ownership marker records the run ID, user ID, repository root, state path, evidence path, lifecycle phase, and binary hash. No process remains after launch. Every later `run` starts a short-lived CLI process in a new `/usr/bin/script` PTY.

If launch fails after creating state, run cleanup before revising or retrying:

```bash
"$CONTROL" cleanup "$RUN_ID"
```

## Doctor

Run doctor after launch and require `doctor: safe`:

```bash
"$CONTROL" doctor "$RUN_ID"
```

This read-only check validates the exact ownership marker, built binary hash, isolated config and database paths, fixture record, absence of an active command, and missing provider credentials inside the cleared environment. It invokes the real `gobankcli --json doctor` command without changing the archive. Refuse to drive the run if doctor fails.

## Drive

The controller syntax is:

```text
control-gobankcli run <run-id> <evidence-id> <human|json|plain> <command> [args...]
```

Each evidence ID may be used once. The controller supplies the isolated `--config`, `--db`, and `--no-input` flags. It records PID, parent PID, start time, command, transcript, finish time, and exit code. Examples:

```bash
"$CONTROL" run "$RUN_ID" status-json json status
"$CONTROL" run "$RUN_ID" query-list json query \
  "select booking_date, amount, description from transactions order by booking_date"
"$CONTROL" run "$RUN_ID" export-stdout human export \
  --from 2026-07-01 --to 2026-07-31 --out -
```

For a complete fresh run, use the one-shot workflow instead of the manual launch and drive commands above. It launches, doctors, drives every mapped feature, asserts the expected output, and cleans up:

```bash
skills/verify-gobankcli/helpers/run-workflow
```

Pass a new run ID as its optional argument when you need a predictable evidence path. Do not pass the ID of an existing manual run. The workflow cleans up on success and attempts safe cleanup after failure.

## Evidence

Evidence stays at `.verification/verify-gobankcli/<run-id>`, which Git ignores. Every CLI action produces:

- `<evidence-id>.command.txt` with the exact binary, arguments, process identity, and timestamps.
- `<evidence-id>.typescript` with the PTY transcript seen by the user.
- `<evidence-id>.exit-code.txt` with the child process exit code.

`launch` also retains the binary hash, build log, synthetic fixture summary, setup transcript, and pre-run worktree status. For a file export, copy the task-owned file into durable evidence before cleanup:

```bash
STATE="$($CONTROL path "$RUN_ID" state)"
"$CONTROL" capture "$RUN_ID" export-july "$STATE/exports/july-2026.csv"
```

Confirm a side effect from a second user-facing view. For CSV export, first export to a file, then repeat with `--out -` and compare the expected rows in both the captured file and PTY transcript. For local archive reads, use `status` plus a separate `query` or `sql` invocation. Never treat one output mode or command alias as proof of another.

Keep all proof synthetic. Before sharing an artifact, inspect it for names, account identifiers, provider sessions, credentials, callback parameters, and copied bank data. The seeded fixture uses only names prefixed with `Synthetic` or `Example`.

## Cleanup

Run cleanup after success and after every failed attempt:

```bash
"$CONTROL" cleanup "$RUN_ID"
```

Cleanup revalidates the ownership marker and exact task prefix before removing anything. If an active PID remains, it records that PID and the expected command, refuses deletion, and asks you to stop that exact PTY command first. It never kills a process. It removes only the run's scratch directory, retains evidence, checks that Git ignores the evidence path, and requires the before and after worktree status to match.

Successful cleanup writes `cleanup.txt` with:

```text
state_removed=true
evidence_retained=true
worktree_unchanged=true
```

## Helpers

- `helpers/control-gobankcli launch <run-id>` builds, initializes, seeds, and records ownership.
- `helpers/control-gobankcli doctor <run-id>` performs the read-only safety check.
- `helpers/control-gobankcli run <run-id> <evidence-id> <mode> <command> [args...]` drives one fresh PTY command.
- `helpers/control-gobankcli capture <run-id> <evidence-id> <state-file>` copies one regular file from task state into durable evidence with its hash, size, and mode.
- `helpers/control-gobankcli path <run-id> <kind>` prints the exact `state`, `evidence`, `config`, `db`, or `binary` path.
- `helpers/control-gobankcli cleanup <run-id>` removes only validated task state and keeps evidence.
- `helpers/run-workflow [run-id]` exercises the complete offline feature map, checks outputs, and cleans up.
- `helpers/seed.go` is compiled by `launch`. Do not run it against any database outside the owned verification state.

All shell helpers must remain executable. If gobankcli's commands, config paths, archive schema, or output shapes change, audit this skill with `$maintain-verification-skill` before relying on old proof.
