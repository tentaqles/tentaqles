---
type: object
description: "The commands and the plugin that put the guard in front of Claude Code and Codex."
status: verified
verified: 723b6558
---

# Agent hooks

`tentaqles claude-hook` and `tentaqles codex-hook`, and the plugin script that calls the first.

## Why this shape

Both agents fail open. Claude Code runs a call whose hook it had to kill; Codex allows anything that is not one deny
object. So there are nested clocks (the decision, the process and, for Claude Code, the script), each longer than the
one inside it and all under the agent's own timeout, and every error path answers a deny. The script's clock starts
before the process does, so it leaves two seconds more: on a slow start, tq's own reason still arrives first. The plugin holds no rules, so
a new rule ships with the CLI. It never takes the binary's location from a variable, because an agent can set
variables.

## Shape

- `internal/cmd/claudehook.go#runPreToolUse` decides under a deadline; `internal/cmd/claudehook.go#gatherGuardInput`
  collects the facts; `internal/cmd/claudehook.go#hookDialect` is how the answer differs between the two agents.
- `internal/cmd/claudehook_main.go#RunMain` adds the process watchdog.
- `internal/cmd/codexhook.go#emitCodexDeny` is the only answer Codex reads as a deny.
- `plugin/hooks/hooks.json` registers the events; `plugin/scripts/tq_hook.sh` finds the binary and is the last clock.
- `internal/cmd/claudehook.go#renderSessionStart` is the preamble every session starts with: the client, its language,
  its tools, what doctor found.

## Connected to

- **Reads:** [resolution](resolution.md), [doctor](doctor.md), [guard](guard.md)
- **Kept in place by:** the [session gate](session-gate.md)
- **Looks like, but is not:** [shell activation](shell-activation.md), the prompt hook

## If you change this

- **Hits:** both agents; the plugin's own version and changelog when `plugin/` changes; the order of the clocks
- **Does not hit:** the rules
- **Guarantees:** [the hook fails closed](../guarantees/hook-fails-closed.md)

## See

- [Hook reference](../../docs/reference/claude-hook.md), `plugin/CLAUDE.md`
