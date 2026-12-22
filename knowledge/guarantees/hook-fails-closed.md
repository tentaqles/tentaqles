---
type: guarantee
description: "The hook never stalls a session, and a call it cannot judge is denied."
status: verified
verified: 723b6558
---

# The hook fails closed

The hook never stalls a session and fails closed. Without it, a slow or crashing check would let the command run,
because the agent runs a call whose hook it had to kill.

## Tests

- `TestHookDeadlinesUnderHarnessTimeouts`: the order of the clocks
- `TestHookStall_SpinningDecisionIsDenied`, `TestHookStall_WatchdogEndsAStuckMainGoroutine`,
  `TestRunMainWatchdogDenies`: a stall is a deny
- `TestPreToolUseGuardPanicDenies`, `TestRunMainHookErrorsDeny`: a crash or an error is a deny
- `test_tq_hook_*` in `plugin/tests/test_tq_hook.py`: the script around it

## See

- [Agent hooks](../objects/agent-hooks.md)
