---
type: guarantee
description: "A claude started by an editor is the open folder's client, with the guard, and ends when the editor stops it."
status: verified
verified: 723b6558
---

# The editor follows the folder

A claude started by an editor is the open folder's client, whatever the editor's environment says, with the guard, and
ends when the editor stops it. Without it, one VS Code window would answer as another client's account.

## Tests

- `TestEditor_TheFolderChoosesTheClient`, `TestEditor_RefusesWhenTheClientIsUnknown`: which client
- `TestEditor_RefusesWithNoGuardHook`: the guard
- `TestEditor_KillingItEndsClaude`: no process left behind

## See

- [Session gate](../objects/session-gate.md)
