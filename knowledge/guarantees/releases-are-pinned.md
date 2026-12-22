---
type: guarantee
description: "The plugin installs from a pinned tag and commit, and both program names are the same bytes."
status: verified
verified: 723b6558
---

# Releases are pinned

The plugin installs from a pinned tag and sha, and the release ships both names as the same bytes. Without the pin, a
moved tag would change what runs before every shell command of every user.

## Tests

- `TestRootMarketplacePin`: the pin's shape; CI also checks that the commit is the tag's and is on `main`
- `TestGoreleaserBuildsOneProgramUnderTwoNames`: the two names

## See

- [Release](../objects/release.md)
