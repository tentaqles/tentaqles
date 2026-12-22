---
type: process
description: "What happens between typing claude or codex in a client folder and the agent's first message."
status: verified
verified: 723b6558
---

# Start an agent session

## Input, movement, output

An agent command goes in, from a shell, `tentaqles run` or VS Code. tentaqles finds the client, checks the guard and
builds the environment. The agent starts as that client, or a refusal says how to fix it.

## Steps

1. The client is the current folder's, or the one named (`internal/cmd/run.go#newRunCmd`). From inside a Claude session,
   another client is refused (`internal/cmd/run.go#refuseOtherWorkspace`).
2. A session, unlike a subcommand such as `claude plugin`, needs the guard: `internal/cmd/run.go#claudeIsSession`, then
   `internal/guardplugin/guardhook.go#CheckSessionGuard`; for Codex, `internal/codexconfig/guard.go#CheckGuard`.
3. From a person's shell, claude gets `--dangerously-skip-permissions` unless a mode was given
   (`internal/cmd/run.go#launchClaudeArgs`). The guard is the check that remains.
4. The environment is built (`internal/envplan/exec.go#Environ`), and the program is looked up on the client's PATH.
5. The agent starts and its session-start hook prints the client's preamble
   (`internal/cmd/claudehook.go#renderSessionStart`).

## If you change this

- **Hits:** shells, editors and scripts, which share this path
- **Does not hit:** a session already running

## See

- [Session gate](../objects/session-gate.md), [judge a command](judge-a-command.md)
