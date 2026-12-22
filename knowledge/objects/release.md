---
type: object
description: "What one version tag publishes, and what outside the repository points into it."
status: verified
verified: 723b6558
---

# Release

One tag ships the CLI, under two names, and the plugin.

## Why this shape

Users install the plugin from the marketplace file on `main`, so `main` may only name a tag that already exists and
passed. That is why the marketplace pin is a second pull request after the tag. It pins a commit as well as a tag, so a
moved tag cannot change what installs.

## Shape

- `.goreleaser.yaml` builds `tentaqles` and `tq` from the same package (`cmd/tentaqles/main.go`); shims and stubs copy
  either one, so they must be the same bytes.
- `.claude-plugin/marketplace.json` is the pin users install from; `plugin/.claude-plugin/marketplace.json` is for local
  development.
- `.github/workflows/release.yml` runs on the tag; `.github/workflows/test.yml` checks the pin.

## Connected to

These point into the repository from outside it, so a green build does not mean a moved path is safe. Do not move them:

- users' install commands fetch `installers/install.sh` and `installers/install.ps1` by raw URL from `main`
- the marketplace entry checks out the folder `plugin/` at the pinned commit, for every client's Claude config
- the Homebrew tap and the Scoop bucket are written by the release

## If you change this

- **Hits:** a new plugin reaches a client only when the plugin's own `version` changes
- **Does not hit:** installed clients, until they update
- **Guarantees:** [releases are pinned](../guarantees/releases-are-pinned.md)

## See

- [Releasing](../../docs/RELEASING.md)
