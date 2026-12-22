---
type: guarantee
description: "No Codex session starts in a client's folder without tentaqles' trusted hooks, and a hook error is a deny."
status: verified
verified: 723b6558
---

# No Codex session without the guard

No Codex session starts in a client's folder without tentaqles' enabled, trusted hooks, and a hook error is a deny.
Codex allows a call whose hook gives no answer, so every error has to be answered.

## Tests

- `TestRunCodex_RefusesWithoutTheHooks`, `TestRunCodex_RefusesHooksOffOptions`: the launcher
- `TestCodexPreToolUse_PanicDenies`, `TestCodexPreToolUse_WatchdogDenies`: errors
- `TestCodexHookProgram`: the hook command Codex can start

## See

- [Session gate](../objects/session-gate.md), [agent config](../objects/agent-config.md)
