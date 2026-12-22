---
type: guarantee
description: "A marker or manifest copied from another client gives a folder no identity."
status: verified
verified: 723b6558
---

# A copied marker lends nothing

A copied marker or manifest lends a folder nothing. Without it, a cloned repository could carry a file that turns a
folder into another client. The same holds for a `.git` file that points at a client's repository without being listed by
it as a worktree.

## Tests

- `TestResolve_MarkerOrManifestOfAnotherClient`: a copied marker or manifest
- `TestResolve_WorktreeLendsNothingUnlisted`: a `.git` file that only points at a repository

## See

- [Resolution](../objects/resolution.md)
