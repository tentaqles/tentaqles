---
type: process
description: "What happens at the prompt when a shell enters, moves between or leaves client folders."
status: verified
verified: 723b6558
---

# Enter and leave a client

## Input, movement, output

The current folder and what the shell carries go in. tentaqles works out what the folder's client wants and prints the
difference as shell text. The shell evaluates it and is that client, or is itself again.

## Steps

1. The prompt hook runs `tentaqles env` (`internal/cmd/env.go#newEnvCmd`). `TQ_ENABLED=0` stops here.
2. The folder is resolved to a client or none (`internal/resolve/resolve.go#Resolve`).
3. The shell's record of old values is decoded; a lost one is handled apart (`internal/envplan/lost.go#LostState`).
4. The client's wants are planned: variables, unsets, PATH (`internal/envplan/want.go#Plan`).
5. The difference is computed, with old values recorded or put back (`internal/envplan/plan.go#DiffWant`).
6. It is printed in the shell's syntax (`internal/shell/emit.go#EmitOpts`).

## If you change this

- **Hits:** six shells and three directions: in, across, out. Also the time every prompt takes.
- **Does not hit:** git's email, which follows the folder without the shell

## See

- [Identity environment](../objects/identity-environment.md), [shell activation](../objects/shell-activation.md),
  [the guarantee](../guarantees/one-identity-per-terminal.md)
