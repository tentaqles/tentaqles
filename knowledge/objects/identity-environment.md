---
type: object
description: "The variables a client's terminal carries, and the record that puts the old ones back."
status: verified
verified: 723b6558
---

# Identity environment

What a client wants of the shell, and the difference from what the shell has.

## Why this shape

State lives in the shell itself, in `__TQ_STATE`, and not on disk, so two terminals in two clients never see each
other. Before a variable changes, its old value is recorded there; leaving puts it back. When the record is lost,
tentaqles cannot know the old values, so it removes everything it could have set instead of guessing.

## Shape

- `internal/envplan/plan.go#Desired`: the variables a client needs, from the catalog's templates.
- `internal/envplan/want.go#Plan`: those, plus what to unset and the client's PATH.
- `internal/envplan/plan.go#DiffWant`: the change to print, and the next `internal/envplan/plan.go#State`.
- `internal/envplan/lost.go#Forget`: the fail-closed path for a lost record.
- `internal/envplan/exec.go#Environ`: the same environment for one command, used by `tentaqles run`.
- The record is compressed because `cmd.exe` reads lines of at most 8,191 characters.

## Connected to

- **Reads:** [resolution](resolution.md), [provider catalog](provider-catalog.md), [PATH mask](path-mask.md)
- **Read by:** [shell activation](shell-activation.md), [session gate](session-gate.md), [doctor](doctor.md)
- **Looks like, but is not:** the `env` block of the client's Claude settings, which is [agent config](agent-config.md)

## If you change this

- **Hits:** entering, moving between clients and leaving, in every shell. Prove the round trip, not only the entry.
- **Does not hit:** the shell syntax, which `internal/shell/emit.go#EmitOpts` owns
- **Guarantees:** [one identity per terminal](../guarantees/one-identity-per-terminal.md)

## See

- [How it works: a client's terminal](../../docs/how-it-works.md#a-clients-terminal)
