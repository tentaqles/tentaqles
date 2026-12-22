---
type: guarantee
description: "A client with browsers opens links in its own profile."
status: verified
verified: 723b6558
---

# Links open in the client's profile

A client with browsers opens links in its own profile. Without it, a login page opens in the profile where another
client is already signed in.

## Tests

- `TestBrowserShims`, `TestOpen_UsesTheClientsProfile`: the profile
- `TestOpen_Refusals`: only web links

## See

- [Browser shims](../objects/browser-shims.md)
