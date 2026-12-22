---
type: object
description: "What tentaqles writes into a client's Claude and Codex settings, and what it leaves alone."
status: verified
verified: 723b6558
---

# Agent config

The part of each client's Claude `settings.json` and Codex `config.toml` that tentaqles owns.

## Why this shape

The user edits the same files. So tentaqles records what it wrote and takes back only that; everything else survives a
render. It writes no permission setting: its hook can deny, never grant.

## Shape

- Claude: `internal/claudesettings/claudesettings.go#Desired` is the wanted content (some variables, the language, the
  status line); `internal/claudesettings/claudesettings.go#Apply` merges it.
- Codex: `internal/codexconfig/codexconfig.go#Render` writes the two hooks and the language line;
  `internal/codexconfig/codexconfig.go#TrustHooks` marks them trusted, since Codex skips a hook nobody reviewed.
- The status line itself is `internal/statusline/statusline.go#Render`.
- `internal/cmd/settings.go#renderIdentityFiles` renders them after a client changes.

## Connected to

- **Reads:** [manifest](manifest.md)
- **Read by:** the agents; the [session gate](session-gate.md) and [doctor](doctor.md) check it
- **Looks like, but is not:** [identity environment](identity-environment.md), which is the shell's

## If you change this

- **Hits:** existing clients only after `tentaqles settings render` or an edit
- **Does not hit:** the plugin's installation, which the agent's own plugin command does
- **Guarantees:** [no Codex session without the guard](../guarantees/no-codex-session-without-guard.md)

## See

- [How it works: Claude Code](../../docs/how-it-works.md#claude-code) and [Codex](../../docs/how-it-works.md#codex)
