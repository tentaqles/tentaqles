---
type: object
description: "The block in the shell profile and the code each shell runs at its prompt."
status: verified
verified: 723b6558
---

# Shell activation

The profile block that turns the prompt hook on, and the text each shell evaluates.

## Why this shape

A program cannot change its parent shell's variables, so the shell must evaluate text tentaqles prints. That text is
built per shell from fixed templates and compared with golden files, because a quoting mistake here runs at every
prompt of every client.

## Shape

- `internal/hooks/hooks.go#Install` writes the block between markers in each profile; `internal/hooks/hooks.go#Remove`
  takes it out. `internal/hooks/hooks.go#DefaultProfiles` lists the files.
- `internal/shell/hooks.go#HookFor` is the script `tentaqles activate` prints; `internal/shell/emit.go#EmitOpts` spells a
  change of variables for one shell.
- Golden files: `internal/shell/testdata`.
- The hook also makes `claude` and `codex` go through `tentaqles run`, the [session gate](session-gate.md).

## Connected to

- **Reads:** [identity environment](identity-environment.md), through `tentaqles env` (`internal/cmd/env.go#newEnvCmd`)
- **Looks like, but is not:** the [agent hooks](agent-hooks.md). `TQ_ENABLED=0` pauses this one only.

## If you change this

- **Hits:** every shell. Update the golden files on purpose and read their diff.
- **Does not hit:** already open terminals, which keep the block they loaded
- **Guarantees:** [one identity per terminal](../guarantees/one-identity-per-terminal.md)

## See

- [Commands: hooks install](../../docs/reference/commands.md#tentaqles-hooks-install)
