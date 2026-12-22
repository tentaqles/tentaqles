---
type: object
description: "How a CLI the client does not use stops resolving by name, without uninstalling it."
status: verified
verified: 723b6558
---

# PATH mask

A client's PATH without the CLIs of providers it does not use.

## Why this shape

A folder that holds only out-of-scope CLIs can be dropped from PATH. A folder shared with other tools cannot, so a mask
folder goes in front of it with a stub for each hidden name. The stub says why the command is missing instead of
leaving a bare "not found". The plan is always built from the PATH before tentaqles changed it, so moving from one
client to another finds the second client's tools again.

## Shape

- `internal/envplan/layer.go#LayerFor` compiles it; `internal/envplan/layer.go#Layer.IsMasked` answers for one name.
- `internal/envplan/pathlist.go#Layer.FilterPath` drops folders and adds the mask.
- `internal/envplan/pathlist.go#MergePath` keeps what the user added to PATH while inside.
- `internal/envplan/mask.go#Layer.WriteMask` writes the stubs to `~/.tentaqles/identities/<client>/path-mask`.

## Connected to

- **Reads:** [scope](scope.md)
- **Read by:** [identity environment](identity-environment.md); `tentaqles run`, which refuses a masked CLI
- **Written by:** `tentaqles settings render` and the commands that edit a client (`internal/cmd/render.go#renderScope`)
- **Looks like, but is not:** a sandbox. A program can still run a CLI by its full path.

## If you change this

- **Hits:** the prompt's speed. The fast path in `Plan` must keep reading no PATH folder when nothing changed.
- **Does not hit:** which CLIs are hidden; that is scope
- **Guarantees:** [other clients' tools are hidden](../guarantees/other-tools-are-hidden.md)

## See

- [How it works: the PATH](../../docs/how-it-works.md#the-path)
