---
type: object
description: "The compiled answer to which CLIs and variables a client's terminal must hide."
status: verified
verified: 723b6558
---

# Scope

`internal/scope/scope.go#For` turns a client's list of providers into two sets: executables to hide and variables to
unset.

## Why this shape

Two providers can claim one CLI: `az` belongs to Azure and to Azure DevOps. So hiding is decided per claim, and a claim
by a provider in scope always wins. For a provider in scope only the shipped catalog's claim counts, so a user file
cannot use it to unhide something else.

## Shape

- `internal/scope/scope.go#Scope.OutOfScopeExecutables` and `internal/scope/scope.go#Scope.OutOfScopeEnv` are the two
  outputs.
- Generic tools, which talk to whatever the project configures, keep their variables
  (`internal/providers/generic.go#Provider.GenericTool`).
- Names that another program may own are never hidden (`internal/providers/generic.go#AmbiguousExecutable`).

## Connected to

- **Reads:** [manifest](manifest.md) (`Scope()`), [provider catalog](provider-catalog.md)
- **Read by:** [PATH mask](path-mask.md), which hides it, and the [guard](guard.md), which denies it
- **Looks like, but is not:** the [guard](guard.md). Scope hides a tool by name in the terminal; the guard judges a command.

## If you change this

- **Hits:** the PATH mask, the variables a client's terminal unsets, `tentaqles run`'s refusal of an out-of-scope CLI,
  the guard's out-of-scope rule
- **Does not hit:** the guard's wrong-cloud rule, which reads the manifest's clouds directly
- **Guarantees:** [other clients' tools are hidden](../guarantees/other-tools-are-hidden.md)

## See

- [Providers: the scope and the PATH](../../docs/reference/providers.md#the-scope-and-the-path)
