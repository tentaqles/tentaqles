<!-- generated from the notes; rebuild: go test ./test/integration -run Knowledge -update-knowledge -->
# Objects

- [Agent config](agent-config.md): What tentaqles writes into a client's Claude and Codex settings, and what it leaves alone.
- [Agent hooks](agent-hooks.md): The commands and the plugin that put the guard in front of Claude Code and Codex.
- [Browser shims](browser-shims.md): How a link opened from a client's terminal lands in that client's browser profile.
- [Client](client.md): One of the developer's customers: a folder with a marker, and an identity folder outside it.
- [Doctor](doctor.md): The read-only checks that say what is wrong with a setup and the line that fixes it.
- [Git identity](git-identity.md): How every repository under a client folder commits with that client's name and email.
- [Guard](guard.md): The pure function that allows or denies one shell command, and its ordered rules.
- [Identity environment](identity-environment.md): The variables a client's terminal carries, and the record that puts the old ones back.
- [Manifest](manifest.md): The client's settings file: email, language, clouds, CLIs, browsers. Names only.
- [PATH mask](path-mask.md): How a CLI the client does not use stops resolving by name, without uninstalling it.
- [Provider catalog](provider-catalog.md): The YAML files that say, for each CLI, which variables move its login and what to hide.
- [Reach form](reach-form.md): The questions of tentaqles reach, and the editor that changes only the keys they own.
- [Release](release.md): What one version tag publishes, and what outside the repository points into it.
- [Resolution](resolution.md): How any folder maps to exactly one client, or to none, and why.
- [Scope](scope.md): The compiled answer to which CLIs and variables a client's terminal must hide.
- [Session gate](session-gate.md): Why claude or codex refuses to start in a client folder until its guard is in place.
- [Shell activation](shell-activation.md): The block in the shell profile and the code each shell runs at its prompt.
- [Test harness](test-harness.md): How tests stay off the real machine: isolated homes, fake programs, latency budgets.
