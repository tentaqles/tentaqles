---
type: object
description: "Why claude or codex refuses to start in a client folder until its guard is in place."
status: verified
verified: 723b6558
---

# Session gate

The check `tentaqles run` makes before it starts an agent.

## Why this shape

A guard that can be missing without anyone noticing is no guard. So the launcher looks for it first and refuses with
the lines that fix it. Subcommands such as `claude plugin install` pass without the check, or the fix itself could not
run. An agent inside a session may start only its own folder's client.

## Shape

- `internal/cmd/run.go#launch.run` is the one path for the shell's `claude` and `codex`, `tentaqles run`, and editors.
- `internal/guardplugin/guardhook.go#CheckSessionGuard`: plugin installed, enabled, running the guard, and not switched
  off by project settings on the way up to the client folder.
- `internal/codexconfig/guard.go#CheckGuard`: both Codex hooks present, enabled and trusted.
- `internal/cmd/editor.go#runEditor`: a claude started by VS Code follows the open folder, not the editor's environment.
- `internal/cmd/run.go#refuseOtherWorkspace`: the restriction on agents.

## Connected to

- **Reads:** [identity environment](identity-environment.md), [agent config](agent-config.md)
- **Protects:** [agent hooks](agent-hooks.md)
- **Looks like, but is not:** a boundary. Starting the agent by its full path skips it.

## If you change this

- **Hits:** the shell, the launcher and VS Code together, and `tentaqles doctor`'s matching findings
- **Does not hit:** neutral folders, where agents start unchanged
- **Guarantees:** [no Claude session without the guard](../guarantees/no-claude-session-without-guard.md),
  [no Codex session without the guard](../guarantees/no-codex-session-without-guard.md),
  [a session runs its own client](../guarantees/session-runs-its-own-client.md),
  [the editor follows the folder](../guarantees/editor-follows-the-folder.md)

## See

- [Hook reference: the plugin is required](../../docs/reference/claude-hook.md#the-plugin-is-required)
