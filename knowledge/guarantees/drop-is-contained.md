---
type: guarantee
description: "drop waits for the client's name, touches no other client, and keeps the user's files."
status: verified
verified: 723b6558
---

# Drop is contained

`drop` deletes nothing before the client's name is typed back, deletes nothing of another client, and keeps the user's
files. The logins it deletes cannot be restored, so the confirmation is the only safety net.

## Tests

- `TestDrop_DeclinedDeletesNothing`, `TestDrop_Refusals`: the name
- `TestDrop_UndoesTheClient`: what goes and what stays

## See

- [Client](../objects/client.md)
