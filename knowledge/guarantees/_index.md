<!-- generated from the notes; rebuild: go test ./test/integration -run Knowledge -update-knowledge -->
# Guarantees

- [Nothing is written before a yes](confirm-before-write.md): reach, add and remove write nothing before a typed yes, and an edit changes only the keys the form owns.
- [A copied marker lends nothing](copied-marker-lends-nothing.md): A marker or manifest copied from another client gives a folder no identity.
- [Drop is contained](drop-is-contained.md): drop waits for the client's name, touches no other client, and keeps the user's files.
- [The editor follows the folder](editor-follows-the-folder.md): A claude started by an editor is the open folder's client, with the guard, and ends when the editor stops it.
- [The hook fails closed](hook-fails-closed.md): The hook never stalls a session, and a call it cannot judge is denied.
- [Links open in the client's profile](links-open-in-client-profile.md): A client with browsers opens links in its own profile.
- [No Claude session without the guard](no-claude-session-without-guard.md): No Claude session starts in a client's folder without the plugin hook.
- [No Codex session without the guard](no-codex-session-without-guard.md): No Codex session starts in a client's folder without tentaqles' trusted hooks, and a hook error is a deny.
- [One identity per terminal](one-identity-per-terminal.md): A client's terminal carries that client's identity and no other, and leaving restores the shell exactly.
- [Other clients' tools are hidden](other-tools-are-hidden.md): A CLI the client does not use does not resolve on its PATH, and its variables are unset.
- [Releases are pinned](releases-are-pinned.md): The plugin installs from a pinned tag and commit, and both program names are the same bytes.
- [A session runs its own client](session-runs-its-own-client.md): From inside a Claude session, tentaqles run starts only the client of its own folder.
- [The wrong identity is blocked](wrong-identity-is-blocked.md): The hook blocks a git command or a provider's CLI under the wrong identity, and lets local work through.
