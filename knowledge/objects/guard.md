---
type: object
description: "The pure function that allows or denies one shell command, and its ordered rules."
status: verified
verified: 723b6558
---

# Guard

`internal/guard/guard.go#Decide`: a command and the facts in, allow or deny with a reason out.

## Why this shape

It is pure: the caller gathers every fact first (`internal/guard/guard.go#Input`), so each rule can be tested as a table
row. It reads text and is not a shell parser: it stops mistakes, not intent. Read-only git is exempt from drift: it
writes no history and touches no remote, so a stale shell is no reason to refuse it.

## Shape

- Order: blocked-command, wrong-cloud, neutral-remote, env-drift, claude-config-drift, git-email-drift, gh-user. The
  first match denies.
- `internal/guard/guard.go#StartsWith` finds a command at the start or after a separator.
- `internal/guard/gitinv.go#ParseGitWords` reads git calls, also inside `sh -c` and similar, three levels deep.
- `internal/guard/heredoc.go#scanHeredocs` finds heredoc bodies, so their text is not read as git calls.
- Cases: `internal/guard/testdata/guard_cases.json`.

## Connected to

- **Fed by:** [agent hooks](agent-hooks.md), which collect facts from [doctor](doctor.md), the manifest and `gh`
- **Looks like, but is not:** the [session gate](session-gate.md), which decides whether an agent may start at all

## If you change this

- **Hits:** Claude Code and Codex together; they share it. Follow
  [change a guard rule](../../playbooks/change-a-guard-rule.md).
- **Does not hit:** file edits and MCP calls, which are never sent here
- **Guarantees:** [the wrong identity is blocked](../guarantees/wrong-identity-is-blocked.md)

## See

- [Hook reference: rules](../../docs/reference/claude-hook.md#rules)
