# Effects: I am changing X, what else moves?

Find your change, open the cards it names, read each card's "If you change this". This index points; when it and a card
disagree, the card is right and this needs a fix.

| Changing | Open | Easy to forget |
|---|---|---|
| a manifest key | [manifest](../objects/manifest.md), [reach form](../objects/reach-form.md) | the manifest reference; the preamble if agents need it |
| how a folder finds its client | [resolution](../objects/resolution.md), [client](../objects/client.md) | links, Windows case, the clients folder's own root |
| a provider's file | [provider catalog](../objects/provider-catalog.md), [scope](../objects/scope.md) | the table in the providers reference; clouds need Go too |
| what a terminal carries | [identity environment](../objects/identity-environment.md) | leaving the folder; a lost record |
| what a terminal hides | [scope](../objects/scope.md), [PATH mask](../objects/path-mask.md) | the prompt's speed; `tentaqles run` |
| shell text or profiles | [shell activation](../objects/shell-activation.md) | golden files for every shell; `cmd.exe`'s line limit |
| git config | [git identity](../objects/git-identity.md) | the file is shared by every client; `drop` undoes it |
| a guard rule | [guard](../objects/guard.md) | Codex shares it; the threat model states it |
| hook timing or answers | [agent hooks](../objects/agent-hooks.md) | three clocks, each inside the next; the docs quote the seconds |
| what blocks a session's start | [session gate](../objects/session-gate.md) | VS Code and doctor share it |
| what is written into agent settings | [agent config](../objects/agent-config.md) | existing clients need `tentaqles settings render` |
| opening links | [browser shims](../objects/browser-shims.md) | login flows |
| a doctor finding | [doctor](../objects/doctor.md) | its section in troubleshooting; two codes feed the guard |
| a path users or CI fetch | [release](../objects/release.md) | nothing in the tree shows these; the card lists them |
| test isolation | [test harness](../objects/test-harness.md) | a new package's `TestMain` |

Also open the [guarantees](../guarantees/_index.md) index: if your change touches a promise there, its tests are the
first thing to run and the last thing to edit.
