---
type: process
description: "What happens between an agent proposing a shell command and the command running or being blocked."
status: verified
verified: 723b6558
---

# Judge a command

## Input, movement, output

The agent's proposed command arrives as JSON. The hook finds the folder's client, gathers the facts and applies the
rules in order. The command runs, or the agent reads why not and what to do instead.

## Steps

1. The agent calls the hook before a shell tool. For Claude Code, `plugin/scripts/tq_hook.sh` finds `tq` and starts the
   outer clock.
2. The process clock starts (`internal/cmd/claudehook_main.go#RunMain`), then the decision's
   (`internal/cmd/claudehook.go#runPreToolUse`).
3. The payload is read (`internal/cmd/claudehook.go#readHookPayload`). A tool that is not a shell is allowed; a payload
   that cannot be read is denied.
4. Facts are gathered: client, drift, git email, and the `gh` user only for a `gh` command
   (`internal/cmd/claudehook.go#gatherGuardInput`); the client's scope, this shell's logins and the clients of the
   folders the command steps into (`internal/cmd/guardfacts.go#addCatalogFacts`).
5. The rules decide (`internal/guard/guard.go#Decide`).
6. The answer goes out in the agent's own form (`internal/cmd/claudehook.go#emitDecision`).

## If you change this

- **Hits:** the wait before every shell command of every session
- **Does not hit:** tools other than the shell

## See

- [Guard](../objects/guard.md), [agent hooks](../objects/agent-hooks.md),
  [hook reference](../../docs/reference/claude-hook.md)
