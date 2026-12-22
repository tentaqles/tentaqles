---
type: guarantee
description: "A client's terminal carries that client's identity and no other, and leaving restores the shell exactly."
status: verified
verified: 723b6558
---

# One identity per terminal

A client's terminal and `tentaqles run` carry that client's identity and no other, and leaving the folder restores the
environment exactly. Without it, a login or a variable of one client follows the developer into the next.

## Tests

- `TestRunClaudeHasTheClientsIdentity`, `TestRunDotResolvesCwd`: `tentaqles run`
- `TestEnv_ScopeLayerRestore`, `TestLayer_EnterAndLeaveRestoresExactly`: the round trip

## See

- [Identity environment](../objects/identity-environment.md), [enter a client](../processes/enter-a-client.md)
