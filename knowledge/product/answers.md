---
type: product
description: "Short true answers to what people ask, each with the page that proves it."
status: verified
verified: 723b6558
---

# Answers

Give the answer, then the link. If the question is not here, the [docs index](../../docs/README.md) routes it.

| Question | Answer | Proof |
|---|---|---|
| Does it store my passwords or tokens? | Manifests hold names only, and one that looks like it holds a token is refused. Each CLI keeps its own login, in the client's folder. | [manifest](../../docs/reference/manifest.md) |
| Is it a sandbox? | No. It prevents mistakes. A program can still use a full path. | [threat model](../../docs/threat-model.md#what-it-does-not-do) |
| Can two terminals be two clients at once? | Yes. The state is in each shell, not on disk. | [how it works](../../docs/how-it-works.md#leaving-restores-everything) |
| Does it install `aws` or `az` for me? | No. Install CLIs as usual; it gives each client its own login for them. | [getting started](../../docs/getting-started.md#before-you-start) |
| Which agents does it guard? | Claude Code and the OpenAI Codex CLI. | [hook reference](../../docs/reference/claude-hook.md) |
| Does it check MCP tools and file edits? | No, only shell commands. | [what it lets through](../../docs/reference/claude-hook.md#what-it-lets-through) |
| Why was my command blocked? | The message names the rule and the fix. | [troubleshooting](../../docs/troubleshooting.md#a-command-is-blocked-by-the-hook) |
| Why will `claude` not start? | The client's plugin is missing or off; the refusal prints the lines to run. | [troubleshooting](../../docs/troubleshooting.md) |
| Does it work in VS Code? | Yes, in its terminal, and for the Claude extension through one setting. | [how it works](../../docs/how-it-works.md#claude-code) |
| Can I add a CLI it does not know? | Yes, with one file. | [adding a provider](../../docs/reference/providers.md#adding-your-own-provider) |
| What happens to a client's logins when I drop it? | They are deleted for good, after you type its name. | [drop](../../docs/reference/commands.md#tentaqles-drop) |
