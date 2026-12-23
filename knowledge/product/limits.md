---
type: product
description: "What tentaqles does not do, so that no doc, answer or slide claims it."
status: verified
verified: 723b6558
---

# Limits

Nothing here may be claimed, in any wording. The [threat model](../../docs/threat-model.md#what-it-does-not-do) is the
home of the security limits; this adds the product ones.

| Not true | True |
|---|---|
| It is a sandbox, or secures one client from another | It prevents mistakes. Every login is readable by the developer's own user. |
| Agents cannot get around it | It reads command text. A script file, an alias or a runner such as `npx` gets past. |
| Agents cannot change identities | The commands refuse inside a Claude session, but that is a convenience check, not a boundary. |
| It controls MCP servers and connectors | It neither adds, removes nor checks them. |
| It installs the CLIs | It isolates the ones already installed. |
| It isolates every tool fully | Some logins are shared by the CLI itself; the catalog's `caveat` says which. |
| It guards every AI agent | Claude Code and Codex. The catalog gives others a config home, not a guard. |
| It keeps Claude's permission prompts | Sessions it launches from a person's shell skip them unless a mode is given. |

Do not state user counts, revenue, customers, certifications or time saved: this repository holds no source for any.
