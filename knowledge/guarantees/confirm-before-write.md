---
type: guarantee
description: "reach, add and remove write nothing before a typed yes, and an edit changes only the keys the form owns."
status: verified
verified: 723b6558
---

# Nothing is written before a yes

`reach` writes nothing before a typed yes, and an edit changes only the keys the form owns. Without it, trying the
command would cost the developer their hand-written settings.

## Tests

- `TestReach_ConfirmsBeforeWriting`, `TestReach_ExistingClientDeclinedChangesNothing`,
  `TestChange_DeclinedWritesNothing`, `TestChange_Refusals`: the yes
- `TestEdit_Providers`, `TestEdit_NoChangeIsTheSameBytes`, `TestEdit_DropsAHandListedIdentity`: the edit

## See

- [Reach form](../objects/reach-form.md), [set up a client](../processes/set-up-a-client.md)
