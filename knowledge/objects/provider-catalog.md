---
type: object
description: "The YAML files that say, for each CLI, which variables move its login and what to hide."
status: verified
verified: 723b6558
---

# Provider catalog

One YAML file per provider in `internal/providers/catalog`, embedded in the binary, plus the user's own under
`~/.tentaqles/providers`.

## Why this shape

Knowledge about a CLI is data, so supporting a new one rarely needs Go. A user file can add a provider or widen what is
hidden, never narrow it: otherwise any file an agent can write could unhide another client's tool. Where a CLI's own
variable does not move every login, the entry says so in `caveat`, because isolation that is silently partial is worse
than none.

## Shape

- The schema is `internal/providers/provider.go#Provider`; `internal/providers/provider.go#Provider.Validate` refuses
  names and values that could break out of a shell line.
- `match` lists the executables, subcommands and variables to hide when the provider is out of scope
  (`internal/providers/match.go#Match`).
- `internal/providers/load.go#LoadAll` merges user files; `internal/providers/load.go#Embedded` is the shipped set alone.
- Install probes and hints are in `internal/detect/detect.go#Check`.

## Connected to

- **Read by:** [scope](scope.md), [identity environment](identity-environment.md), manifest checks, the reach form's lists
- **Looks like, but is not:** the guard's cloud list, `internal/guard/guard.go#CloudCLIs`, which is separate and fixed

## If you change this

- **Hits:** what every client's terminal hides and the [guard](guard.md) denies, in client folders and outside them.
  Follow [add a provider](../../playbooks/add-a-provider.md).
- **Does not hit:** the wrong-cloud rule. A new cloud also needs `CloudCLIs`, and
  `internal/manifest/manifest.go#CloudProviders` with `internal/manifest/manifest.go#cloudIdentity`.
- **Guarantees:** [other clients' tools are hidden](../guarantees/other-tools-are-hidden.md)

## See

- [Providers reference](../../docs/reference/providers.md)
