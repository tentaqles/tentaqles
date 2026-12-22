# Knowledge: how to walk it

This is a map of the repository. The source, the tests and `docs/` stay the source of truth: a card says why a thing
has its shape, what it touches and where to look, and cites the file. It never restates what the file says better.

| Shelf | Answers | Start at |
|---|---|---|
| objects | What is this, and why is it shaped this way? | [index](objects/_index.md) |
| processes | What happens, in order, when...? | [index](processes/_index.md) |
| guarantees | What must stay true, and which tests keep it? | [index](guarantees/_index.md) |
| effects | I am changing X: what else moves? | [index](effects/CONTEXT.md) |
| product | How do we describe this, and what must we not claim? | [index](product/_index.md) |

Open an index, then one note. Follow a citation to source before you act on a claim. The rules for notes are in
[_meta/schema.md](_meta/schema.md); a new note is a copy of a file in `_templates/`.

## Words that collide

| Word | Means here | Not to be confused with |
|---|---|---|
| client | one of the developer's customers: a folder and an identity | an API client |
| workspace | the code's name for a client (`internal/resolve/resolve.go#Workspace`, `TQ_WS`) | a VS Code or npm workspace |
| clients folder, base | the parent folder of client folders (`internal/registry/registry.go#Config`) | a client folder |
| marker | `.tentaqles.yaml` in the client folder: a name and nothing else | the manifest |
| manifest | `~/.tentaqles/identities/<client>/manifest.yaml`: the settings | the marker; the marketplace manifest |
| identity | the client's whole persona; in a manifest, `identities:` is the list of CLIs with their own config home | a git identity alone |
| scope | every provider the client uses; everything else is hidden | OAuth scopes |
| neutral | a folder that belongs to no client | unreadable: a client folder whose manifest does not load |
| guard | the decision on one shell command (`internal/guard/guard.go#Decide`) | the plugin, which only carries it; the session gate |
| hook | the agent's hook (`claude-hook`, `codex-hook`), or the shell's prompt hook (`internal/hooks/hooks.go#Install`): say which | git hooks |
| `tq` | a second name of the same binary | a separate program |

## What is not real

[product/limits.md](product/limits.md) lists what tentaqles does not do. If a request, an issue or an old note assumes
one of those, it is not a bug and not a feature to document.
