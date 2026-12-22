---
type: object
description: "The read-only checks that say what is wrong with a setup and the line that fixes it."
status: verified
verified: 723b6558
---

# Doctor

`tentaqles doctor`: expected state against actual state, each finding with a fix.

## Why this shape

It never changes anything, so an agent can run it safely, and the hook can use it on every call. That second use sets a
limit: the report for one folder must stay fast, with no network.

## Shape

- `internal/doctor/doctor.go#Run` checks every client; `internal/doctor/cwd.go#RunForCwd` checks one folder for the hook.
- A finding is a level, a code, a message and a fix (`internal/doctor/doctor.go#Finding`). Codes are public: users search
  for them.
- New checks can register from their own file (`internal/doctor/registry.go#Register`).

## Connected to

- **Reads:** nearly everything, and writes nothing
- **Read by:** [agent hooks](agent-hooks.md), which pass its codes to the [guard](guard.md)
- **Looks like, but is not:** the [session gate](session-gate.md), which refuses; doctor only reports

## If you change this

- **Hits:** a new or renamed code needs its section in `docs/troubleshooting.md`; `env-drift` and `claude-config-drift`
  are also inputs of the guard
- **Does not hit:** what other commands do; none of them waits for doctor to pass

## See

- [Troubleshooting](../../docs/troubleshooting.md)
