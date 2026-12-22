# tentaqles

An identity isolator for developers who work for several clients. One folder per client: a terminal or an AI agent
opened in it carries that client's accounts, tools and language, and no other client's. Go CLI, plus a Claude Code
plugin that blocks a git, `gh` or cloud command about to run under the wrong identity.

This file routes. Read it, then one or two more files, never the whole tree.

## Where things live

| Folder | What it holds |
|---|---|
| `cmd/`, `internal/` | the program; [knowledge/objects](knowledge/objects/_index.md) has a card for every package |
| `plugin/` | the Claude Code plugin: a bridge to `tentaqles claude-hook`, installed from a pinned tag |
| `docs/` | what users read; [docs/README.md](docs/README.md) is its index |
| `knowledge/` | how the software works, what must stay true, what a change moves, how we describe the product |
| `playbooks/` | how recurring work is done, each with its inputs and its check |
| `test/integration/` | git end to end, the release config, the docs, and the test that holds `knowledge/` to the code |
| `installers/`, `.goreleaser.yaml`, `.github/` | release and CI |

## Go to

| If you are | Read | Then |
|---|---|---|
| asked how something works | [objects](knowledge/objects/_index.md) or [processes](knowledge/processes/_index.md) | the one card; its citations lead to source |
| about to change something | [playbooks/change.md](playbooks/change.md) | the playbook's check |
| asking what else a change moves | [effects](knowledge/effects/CONTEXT.md) | the cards it names |
| adding a provider | [playbooks/add-a-provider.md](playbooks/add-a-provider.md) | its check |
| adding or changing a command | [playbooks/add-a-command.md](playbooks/add-a-command.md) | its check |
| touching what the hook blocks | [playbooks/change-a-guard-rule.md](playbooks/change-a-guard-rule.md) | the owner's yes |
| cutting a release | [docs/RELEASING.md](docs/RELEASING.md) | the release workflow passes |
| helping someone use tentaqles | [playbooks/help-a-user.md](playbooks/help-a-user.md) | `tentaqles doctor` is clean |
| writing about the product | [playbooks/tell-the-story.md](playbooks/tell-the-story.md) | every claim has a source |
| unsure what a word means here | [knowledge/CONTEXT.md](knowledge/CONTEXT.md) | |

## Rules

- **Guarantees.** Each file in [knowledge/guarantees](knowledge/guarantees/_index.md) is a promise and the tests that
  keep it. Weakening, skipping or removing one of those tests needs the owner's yes.
- **Identity.** This repo commits as `reach@tentaqles.ai` (local config). Check `git config user.email` first.
- **Secrets.** Never commit one. Manifests hold names only.
- **Real state.** A test never touches the real `~/.tentaqles`; see [the test harness](knowledge/objects/test-harness.md).
- **Words.** English. Conventional commits. User-facing text says `tentaqles <command>`; `tq` is its alias.
- **Windows.** Run `go test` and git through PowerShell.
