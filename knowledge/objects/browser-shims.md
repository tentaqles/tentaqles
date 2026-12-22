---
type: object
description: "How a link opened from a client's terminal lands in that client's browser profile."
status: verified
verified: 723b6558
---

# Browser shims

Three small programs per client that open a URL in the client's Chrome or Edge profile.

## Why this shape

Login flows open links through `BROWSER`, `xdg-open` or `open`, so those are the names covered. The browser is started
from its install path with a named profile, never through the system's default handler, which knows nothing about
clients. The shims are copies of the tentaqles binary, which acts by the name it was started with.

## Shape

- `internal/envplan/shims.go#WriteShims` writes them to `~/.tentaqles/shims/<client>`.
- `internal/cmd/open.go#ShimMain` is what a shim runs; anything that is not one web URL goes to the real program.
- `internal/browser/browser.go#Args` builds the command; `internal/browser/browser.go#ValidateURL` accepts http and https
  only.

## Connected to

- **Reads:** [manifest](manifest.md) (`browsers:`)
- **Put on PATH by:** [identity environment](identity-environment.md)
- **Looks like, but is not:** the [PATH mask](path-mask.md): shims do something, stubs only refuse

## If you change this

- **Hits:** `gh auth login` and most login flows
- **Does not hit:** a link clicked in the terminal window, which the operating system opens
- **Guarantees:** [links open in the client's profile](../guarantees/links-open-in-client-profile.md)

## See

- [How it works: browsers](../../docs/how-it-works.md#browsers)
