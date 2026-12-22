# Change a guard rule

One job: change what the hook blocks or allows without opening a hole or blocking ordinary work.

## Inputs

- Reference (every run): [guard](../knowledge/objects/guard.md)
- Reference (every run): [the wrong identity is blocked](../knowledge/guarantees/wrong-identity-is-blocked.md) and
  [the hook fails closed](../knowledge/guarantees/hook-fails-closed.md)

## Process

1. Write the cases first, in `internal/guard/testdata/guard_cases.json`: commands that must now be denied, and their
   nearest neighbours that must still pass.
2. Change `internal/guard/guard.go#Decide`. It stays pure; a new fact is gathered in
   `internal/cmd/claudehook.go#gatherGuardInput`, within the deadline.
3. Give the deny a rule name, what was expected, what was found, and a line that fixes it.
4. Update the rules table in `docs/reference/claude-hook.md`, and `docs/threat-model.md` if a promise or a limit moved.
5. Finish with [change](change.md), from step 5.

## Outputs

- Cases, rule, docs, a changelog line

## Check

The owner reads the new cases and says yes. Then `TestCanonicalSuite` passes, for Claude Code and Codex alike.
