---
type: object
description: "The questions of tentaqles reach, and the editor that changes only the keys they own."
status: verified
verified: 723b6558
---

# Reach form

The data side of `reach`, `add` and `remove`: options, answers, and what they do to a manifest.

## Why this shape

The questions are one thing and their meaning another, so `add cloud aws` and the form's cloud screen take the same
path. An edit changes only the keys the form owns, so a developer's comments and hand-written keys survive.

## Shape

- `internal/reach/reach.go#Answers` is what the form collects; `internal/reach/apply.go#Change` is what `add` and `remove`
  mean; `internal/reach/edit.go#Edit` rewrites the manifest.
- The screens are in `internal/cmd/reach.go#runReachForm`; the typed confirmation is `internal/cmd/reach.go#confirm`.
- The banner is a replaceable asset printed by `internal/banner/banner.go#Print`.
- `reach`, `add`, `remove` and `drop` refuse to run inside a Claude Code session.

## Connected to

- **Reads:** [provider catalog](provider-catalog.md) for its lists
- **Writes:** [manifest](manifest.md), then [agent config](agent-config.md), mask and shims
- **Looks like, but is not:** `internal/workspace/scaffold.go#Add`, which creates; this edits

## If you change this

- **Hits:** the form, `add` and `remove` together
- **Does not hit:** keys the form does not own
- **Guarantees:** [nothing is written before a yes](../guarantees/confirm-before-write.md)

## See

- [Commands: reach](../../docs/reference/commands.md#tentaqles-reach)
