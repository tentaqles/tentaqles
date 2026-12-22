---
type: guarantee
description: "The hook blocks a git, gh or cloud command under the wrong identity, and lets local work through."
status: verified
verified: 723b6558
---

# The wrong identity is blocked

The hook blocks a git, `gh` or cloud command under the wrong identity, never read-only git for drift, and allows local
commands. Both halves matter: a guard that blocks ordinary work gets turned off.

## Tests

- `TestCanonicalSuite`: the table of cases
- `TestReadOnlyGitExemptFromEnvDrift`: read-only git passes in a stale shell
- `TestNeutralRemoteNamesReach`: the message outside every client names the fix
- `TestReach_GuardsTheNewClient`: a client is guarded from its first session

## See

- [Guard](../objects/guard.md), [judge a command](../processes/judge-a-command.md)
