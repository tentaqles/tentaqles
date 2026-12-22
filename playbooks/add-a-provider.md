# Add a provider

One job: a CLI gets its own login per client, and disappears for clients that do not use it.

## Inputs

- Working (this run): the CLI's own documentation on where it keeps its login and which variable moves it
- Reference (every run): [provider catalog](../knowledge/objects/provider-catalog.md)
- Example: `internal/providers/catalog/gh.yaml`

## Process

1. Look for it in `internal/providers/catalog` first, by executable name: a CLI may be there without its cloud wired up.
2. Find the variable that moves the login, and prove it: log in with it set, and see the file land there. If some logins
   stay behind, write that in `caveat`.
3. Write `internal/providers/catalog/<id>.yaml`. In `match`, list every executable and variable that is this provider's
   alone.
4. If another provider claims the same executable, claim subcommands instead.
5. A cloud also needs, in Go:
   - `internal/guard/guard.go#CloudCLIs`, so the wrong-cloud rule knows its CLI. That changes a guard rule, so the first
     step and the check of [change a guard rule](change-a-guard-rule.md) apply;
   - `internal/manifest/manifest.go#CloudProviders`, `internal/manifest/manifest.go#cloudIdentity`,
     `internal/manifest/manifest.go#Manifest.HasCloudIdentity`, and `internal/manifest/manifest.go#CloudProviderName` for
     other spellings;
   - `internal/reach/reach.go#CloudOptions` and `internal/reach/reach.go#cloudCLI`, for `reach` and `add cloud` to offer it;
   - the cloud lists in `docs/reference/claude-hook.md` and `docs/reference/manifest.md`.
6. Add its row to the catalog table in `docs/reference/providers.md`.
7. Finish with [change](change.md), from step 5.

## Outputs

- The YAML file, the row, a changelog line

## Check

`TestCatalogMatchLists` passes, and in a client that uses the provider `tentaqles login <client> <id>` puts the login
under that client's folder.
