---
type: object
description: "How every repository under a client folder commits with that client's name and email."
status: verified
verified: 723b6558
---

# Git identity

Git's own `includeIf` rules, written by tentaqles, one per client folder.

## Why this shape

Git picks the identity from the repository's location, so it is right in any terminal, editor or tool, even one that
never loaded the shell hook. Outside every client folder there is no email at all: git refuses to commit instead of
guessing. Logins are never touched here.

## Shape

- `internal/gitcfg/gitcfg.go#WriteWorkspace` writes `.gitconfig-tentaqles` in the client folder.
- `internal/gitcfg/gitcfg.go#Sync` rewrites `~/.gitconfig-tentaqles`, one rule per client
  (`internal/workspace/syncgit.go#SyncGit` gathers them).
- `internal/gitcfg/gitcfg.go#EnsureGlobal` adds the include and `user.useConfigOnly` to `~/.gitconfig`.

## Connected to

- **Reads:** [manifest](manifest.md), [client](client.md)
- **Read by:** [guard](guard.md), which compares the effective email; [doctor](doctor.md)
- **Looks like, but is not:** the `gh` login, which is a config home in the
  [identity environment](identity-environment.md)

## If you change this

- **Hits:** a global file every client shares. A mistake is wrong for all of them at once.
- **Does not hit:** repositories outside clients folders, beyond the missing default email
- **Guarantees:** [the wrong identity is blocked](../guarantees/wrong-identity-is-blocked.md)

## See

- [How it works: git](../../docs/how-it-works.md#git)
