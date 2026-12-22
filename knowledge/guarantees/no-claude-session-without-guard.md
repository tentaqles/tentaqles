---
type: guarantee
description: "No Claude session starts in a client's folder without the plugin hook."
status: verified
verified: 723b6558
---

# No Claude session without the guard

`tentaqles run`, and so the shell's `claude`, starts no Claude session in a client's folder without the plugin hook.
Without it, a missing plugin would look exactly like a working one.

## Tests

- `TestRun_RefusesWithNoGuardHook`, `TestRun_DisabledPluginIsNoHook`, `TestRun_ForeignHookIsNoHook`: the client's config
- `TestRun_ProjectSettingsCountToo`: a project's settings cannot switch it off

## See

- [Session gate](../objects/session-gate.md)
