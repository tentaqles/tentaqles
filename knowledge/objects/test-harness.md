---
type: object
description: "How tests stay off the real machine: isolated homes, fake programs, latency budgets."
status: verified
verified: 723b6558
---

# Test harness

`internal/testutil`: what keeps a test run away from the developer's own identities.

## Why this shape

This program edits git config, shell profiles and login folders. A test that forgets to isolate itself would edit the
developer's real ones, so isolation is per package, before any test runs, and external CLIs are fakes that record how
they were called.

## Shape

- `internal/testutil/home.go#HomeRun`: a package whose tests touch `TQ_HOME`, `HOME` or `USERPROFILE` calls it from its
  `TestMain`.
- `internal/testutil/fakeprog.go#NewFakeProgram`: a fake CLI with a log to assert on.
- `internal/testutil/latency.go#CheckLatency`: a time budget for code on the prompt or hook path.

## Connected to

- **Used by:** the tests of the packages above it
- **Looks like, but is not:** `test/integration`, which runs real git and reads the release config, the docs and this map

## If you change this

- **Hits:** the safety of every test run on a developer's machine
- **Does not hit:** the shipped binary

## See

- [The change playbook](../../playbooks/change.md) for the commands
