---
type: guarantee
description: "A CLI the client does not use does not resolve on its PATH, and its variables are unset."
status: verified
verified: 723b6558
---

# Other clients' tools are hidden

A CLI of a provider outside the client's scope does not resolve on its PATH (dropped, or masked in a shared folder), its
variables are unset, and an in-scope claim always wins. Without it, an agent asked for a server on the wrong cloud finds
a working tool and uses it.

## Tests

- `TestEnv_ScopeReferenceScenario_PATH`, `TestEnv_ScopeReferenceScenario_SharedFolder`: the PATH
- `TestRun_OutOfScopeCLIRefused`: `tentaqles run`, by any spelling
- `TestOutOfScopeExecutables`, `TestSubcommandClaimKeepsTheCLI`, `TestOutOfScopeEnv`,
  `TestInScopeClaimIsTheEmbeddedOne`: which claims win
- `TestCatalogMatchLists`, `TestUserOverrideExtendsMatch`: the catalog, and that a user file only widens it

## See

- [Scope](../objects/scope.md), [PATH mask](../objects/path-mask.md)
