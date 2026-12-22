---
type: object
description: "How any folder maps to exactly one client, or to none, and why."
status: verified
verified: 723b6558
---

# Resolution

`internal/resolve/resolve.go#Resolve` takes a folder and the registered clients folders and answers with one client, or
with none and a reason.

## Why this shape

Everything asks the same function, so the prompt, the launcher and the hook cannot disagree about who a folder belongs
to. There are three answers, not two. "Neutral" is a folder with no client. "Unreadable" is a client folder whose
manifest does not load: it must not fall back to neutral, because that would quietly drop the guard's expectations.

## Shape

- The clients folders come from `~/.tentaqles/config.yaml` (`internal/registry/registry.go#Load`).
- Paths are compared after links are resolved, for the longest part that exists
  (`internal/registry/registry.go#Normalize`), and without case on Windows.
- The marker, the folder and the manifest must agree on the name; `internal/resolve/resolve.go#Result` carries why not.
- `TQ_HOME` moves the whole state folder (`internal/paths/paths.go#Home`).

- A git worktree kept outside every clients folder is its repository's client
  (`internal/resolve/worktree.go#worktreeRepo`), when the repository lists it and the two name each other. Inside a
  clients folder, the folder still decides.

## Connected to

- **Reads:** [client](client.md), [manifest](manifest.md)
- **Read by:** every command that acts for a client, both [agent hooks](agent-hooks.md), [doctor](doctor.md)
- **Looks like, but is not:** `TQ_WS`, which says what the shell carries now. A difference between the two is drift.

## If you change this

- **Hits:** every entry point at once. Test nested folders, links, case, and a clients folder's own root.
- **Does not hit:** what a client's environment contains; that starts from the resolved manifest
- **Guarantees:** [a copied marker lends nothing](../guarantees/copied-marker-lends-nothing.md),
  [one identity per terminal](../guarantees/one-identity-per-terminal.md)

## See

- [How it works: from a folder to its client](../../docs/how-it-works.md#from-a-folder-to-its-client)
