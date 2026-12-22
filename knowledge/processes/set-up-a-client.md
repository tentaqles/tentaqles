---
type: process
description: "What tentaqles reach writes to make a folder a client, in order, and what add and remove redo."
status: verified
verified: 723b6558
---

# Set up a client

## Input, movement, output

A folder and a person's answers go in. After a typed yes, the identity is written from the outside in. The folder is a
client, and its next terminal and its first agent session are too.

## Steps

1. Refuse inside a Claude session; show the banner; ask (`internal/cmd/reach.go#newReachCmd`).
2. Say what will be written and wait for `yes` (`internal/cmd/reach.go#confirm`).
3. Create the identity folders, the manifest, the folder's git identity, then the marker; register the clients folder
   and git's rules (`internal/workspace/scaffold.go#Add`).
4. Render the agents' settings, the PATH mask and the browser shims (`internal/cmd/settings.go#renderIdentityFiles`).
5. Install the plugin into the client's Claude config (`internal/cmd/reach.go#installGuardPlugin`).
6. Add the activation block to the shell profiles that lack it (`internal/cmd/reach.go#reachHooks`).

`add`, `remove` and the menu change an existing manifest, then render again (`internal/cmd/reach.go#applyEdit`).

## If you change this

- **Hits:** `drop`, which must undo every file this writes
- **Does not hit:** installing the CLIs themselves, which tentaqles leaves to the developer

## See

- [Client](../objects/client.md), [reach form](../objects/reach-form.md),
  [what the commands write](../../docs/how-it-works.md#what-the-commands-write)
