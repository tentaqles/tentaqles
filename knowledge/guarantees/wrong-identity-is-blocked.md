---
type: guarantee
description: "The hook blocks a git command or a provider's CLI under the wrong identity, and lets local work through."
status: verified
verified: 723b6558
---

# The wrong identity is blocked

The hook blocks a git command, or a CLI of any catalog provider, under the wrong identity, never read-only git for
drift, and allows local commands. Both halves matter: a guard that blocks ordinary work gets turned off.

## Tests

- `TestCanonicalSuite`: the table of cases
- `TestReadOnlyGitExemptFromEnvDrift`: read-only git passes in a stale shell
- `TestNeutralRemoteNamesReach`: the message outside every client names the fix
- `TestReach_GuardsTheNewClient`: a client is guarded from its first session
- `TestHook_DeniesWhatTheTerminalHides`: the hook and the terminal agree on what is the client's
- `TestHook_LoginDrift`, `TestHook_GHUserIsTheOneTheCommandRunsAs`: a CLI is judged by the login it would run with
- `TestHook_OtherClientsFolder`: stepping into another client's folder is not a way in

## See

- [Guard](../objects/guard.md), [judge a command](../processes/judge-a-command.md)
