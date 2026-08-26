# Setup and diagnostics

Users initialize local paths with `init` and inspect config, archive, and credential presence with `doctor`.

## Sub-features

- `setup-init` writes a starter config into the isolated home and reports its paths.
- `setup-build` identifies the exact compiled binary by SHA-256.
- `doctor-json` reports that config and database exist without printing secret values.
- `doctor-offline` reports both providers as unconfigured inside the cleared environment.

## How to get to it (user POV)

- Run `gobankcli --json init --force` in a terminal.
- Run `gobankcli --json doctor` in a terminal.
- Run `gobankcli --version` to inspect a published build. The controller records the source-built binary hash because this checkout's version is `dev`.

## Driving it with control-gobankcli

Preconditions:

- Choose a new run ID whose state and evidence paths do not exist.
- Run from the repository root.

- **Initialize.** Run `"$CONTROL" launch <run-id>`. Launch drives `init --force` through a fresh PTY. `setup-init.typescript` reports `written: true` and paths below the owned scratch directory.
- **Check ownership.** Run `"$CONTROL" doctor <run-id>`. It prints `doctor: safe`, the task state, the binary path, and `provider_credentials: absent`.
- **Capture doctor output.** Run `"$CONTROL" run <run-id> doctor-json json doctor`. Exit code `0`; the transcript contains `config_exists: true`, `db_exists: true`, and both provider configuration booleans as `false`.
- **Proof.** Retain `build.txt`, `synthetic-fixture.json`, `setup-init.*`, and `doctor-json.*`.

## Gotchas

- `init` can overwrite a config. The controller points it only at new task state and refuses reused state.
- A developer shell may contain provider credentials. The controller uses `env -i`; do not bypass it.
- `doctor` reports credential presence, not connectivity. Missing credentials are the required offline result here.
- Provider command success is outside this feature and invalidates a synthetic-only run.
