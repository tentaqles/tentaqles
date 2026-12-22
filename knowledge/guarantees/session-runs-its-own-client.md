---
type: guarantee
description: "From inside a Claude session, tentaqles run starts only the client of its own folder."
status: verified
verified: 723b6558
---

# A session runs its own client

A Claude session runs only its own folder's client. Without it, an agent could reach another client's logins with one
`tentaqles run` line. A developer's own terminal runs any client.

## Tests

- `TestRunOtherClient_RefusedForAgents`, `TestRunOtherClient_NeutralFolderRefused`,
  `TestRunOtherClient_InheritedEnvIgnored`: agents
- `TestRunOtherClient_HumanAllowed`: people

## See

- [Session gate](../objects/session-gate.md)
