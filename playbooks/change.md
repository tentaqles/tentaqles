# Change the software

One job: a change that is proven, documented and safe to merge.

## Inputs

- Reference (every run): [effects](../knowledge/effects/CONTEXT.md), and only the cards it names for this change
- Reference (every run): [guarantees](../knowledge/guarantees/_index.md)

Do not load the other cards, or `docs/` whole.

## Process

1. Say what done means as a check that can fail. For a bug, that is a test that fails now.
2. Branch; never commit to `main`. Worktrees go in `.claude/worktrees/<topic>`.
3. Name the guarantees the change touches. If one of their tests must weaken, stop and ask the owner.
4. Write the change and its test. A package whose tests touch the home folder runs `internal/testutil/home.go#HomeRun`
   from its `TestMain`.
5. Update the docs page that owns the fact, the card if its "why" or "hits" changed, and `CHANGELOG.md` under
   `[Unreleased]`. A change under `plugin/` also gets a line in `plugin/CHANGELOG.md`.
6. Run `go vet ./...`, `go build ./...`, `go test ./... -count=1`. If `plugin/` changed, also
   `PYTHONPATH=plugin python -m pytest plugin/tests -q` (Git Bash on Windows).
7. Read the whole diff as a reviewer would, and confirm each doubt in the code.

## Outputs

- A branch with a conventional commit, authored by `reach@tentaqles.ai`

## Check

CI is green on three systems: vet, tests, build, `govulncheck`, the marketplace pin and the plugin suite. The knowledge
tests are part of `go test`; when one fails, the map is wrong or the change is, so find out which before editing either.
