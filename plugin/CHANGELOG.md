# Changelog

Notable changes to the Tentaqles plugin. Versions follow [semver](https://semver.org/).

## [Unreleased]

## [0.17.1] - 2026-12-21

- `scripts/tq_hook.sh` stops a tq that has not answered at 8 seconds (was 7) and kills it at 9, two seconds after tq's
  own watchdog, so a slow process start no longer hides tq's reason behind `status 143`.
- The install link in the hook's messages points at the README's "Get started" section; it named a section that no longer
  exists.

- The README describes the session-start preamble in full; a comment in `scripts/tq_hook.sh` no longer names a
  removed plan step. No behaviour change.

## [0.17.0] - 2026-11-08

- **The plugin is the identity check.** Its PreToolUse hook, on `^(Bash|PowerShell)$`, runs
  `tentaqles claude-hook pre-tool-use` through `scripts/tq_hook.sh` and blocks a shell command under the wrong
  identity: the wrong git email, gh user or cloud, a stale shell, a remote command outside every client folder.
  File edits and MCP tools never start a tentaqles process.
- Its SessionStart hook runs `tentaqles claude-hook session-start`: the client, its git identity and the rules.
- The hook fails closed: with no tentaqles on PATH, or a check that does not answer in time, the call is denied.
- Installs from the root marketplace of `github.com/tentaqles/tentaqles`, pinned to a release tag and its commit.
