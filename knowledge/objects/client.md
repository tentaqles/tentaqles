---
type: object
description: "One of the developer's customers: a folder with a marker, and an identity folder outside it."
status: verified
verified: 723b6558
---

# Client

A direct child of a clients folder that holds a marker. The code calls it a workspace.

## Why this shape

The folder holds only a name. The settings live outside it, under `~/.tentaqles`, so a repository someone clones into
a client folder cannot change who the terminal is. The marker is written after the manifest and the identity folders,
so an interrupted setup does not leave a folder that claims to be a finished client.

## Shape

- In the folder: `.tentaqles.yaml`, the marker (`internal/manifest/marker.go#Marker`), and `.gitconfig-tentaqles`.
- Outside: `~/.tentaqles/identities/<client>/` with the manifest and one folder per CLI
  (`internal/paths/paths.go#IdentityDir`), private to the user.
- Names match `internal/workspace/scaffold.go#NameRe`. Creation is `internal/workspace/scaffold.go#Add`.

## Connected to

- **Owns:** [manifest](manifest.md), [git identity](git-identity.md)
- **Read by:** [resolution](resolution.md), which decides whether a folder is one
- **Looks like, but is not:** a folder with a copied marker. The name must match the folder, or it is neutral.

## If you change this

- **Hits:** resolution, [set up a client](../processes/set-up-a-client.md), `drop` (`internal/cmd/drop.go#planDrop`)
- **Does not hit:** the user's own files in the folder
- **Guarantees:** [a copied marker lends nothing](../guarantees/copied-marker-lends-nothing.md),
  [drop is contained](../guarantees/drop-is-contained.md)

## See

- [How it works: from a folder to its client](../../docs/how-it-works.md#from-a-folder-to-its-client)
