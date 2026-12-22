---
type: object
description: "The client's settings file: email, language, clouds, CLIs, browsers. Names only."
status: verified
verified: 723b6558
---

# Manifest

`~/.tentaqles/identities/<client>/manifest.yaml`, parsed into `internal/manifest/manifest.go#Manifest`.

## Why this shape

It is the one input every other part derives from: the environment, the hidden tools, the guard's expectations, the
agent's settings. It holds names only, and a value shaped like a token makes the load fail
(`internal/manifest/manifest.go#LooksLikeSecret`), so the file is safe to read into an agent's context.

## Shape

- Schema `tentaqles-client-v2`; every check runs in `internal/manifest/manifest.go#Parse`.
- `identities`, the clouds, the git and email providers and `scope:` add up to the client's
  [scope](scope.md) (`internal/manifest/scope.go#Manifest.Scope`).
- A cloud named in `cloud:` counts as an identity even when `identities:` omits it
  (`internal/manifest/manifest.go#Manifest.IdentityNames`): the guard must not allow a cloud CLI with no private home.
- The language is a tag; empty means English, United States (`internal/manifest/language.go#Languages`).

## Connected to

- **Reads:** the [provider catalog](provider-catalog.md), which says which ids exist
- **Read by:** resolution, scope, [identity environment](identity-environment.md), [agent config](agent-config.md), guard
- **Written by:** creation, and [the reach form](reach-form.md), which edits only the keys it owns
- **Looks like, but is not:** the marker `.tentaqles.yaml`, which holds only a name

## If you change this

- **Hits:** a new key needs a struct field, a check in `Parse`, the edit path in `internal/reach/edit.go#Edit` if the
  form owns it, and a row in the manifest reference
- **Does not hit:** the marker or its schema
- **Guarantees:** [nothing is written before a yes](../guarantees/confirm-before-write.md)

## See

- [Manifest reference](../../docs/reference/manifest.md)
