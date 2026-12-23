# The Claude Code hook

For anyone who runs Claude Code in a client's folder and wants to know exactly what the tentaqles plugin checks,
what it blocks, what it prints, and what it lets through.

The tentaqles plugin (`plugin/`) registers two hooks in a client's Claude Code config. `tentaqles reach` installs it
for a new client. Both hooks run `plugin/scripts/tq_hook.sh`, which finds the `tq` binary and runs
`tentaqles claude-hook <event>` with the hook's JSON on stdin. The script looks for `tq` on PATH, then in
`~/.tentaqles/bin`, `~/.local/bin` and, on Windows, `%LOCALAPPDATA%\tentaqles\bin`. No environment variable and
nothing in the plugin folder picks the binary.

| Hook | Event | Matcher | Timeout |
|---|---|---|---|
| `tq_hook.sh session-start` | SessionStart | every session | 15 s |
| `tq_hook.sh pre-tool-use` | PreToolUse | `^(Bash\|PowerShell)$` | 15 s |

## `session-start`

Prints a preamble that Claude Code adds to the session's context. For a folder of a client named acme whose language
is Portuguese (Brazil):

```text
Client: acme
Language: Portuguese (Brazil) (pt-BR). Write every report, document, email and message for this client's people (clients and teammates) in Portuguese (Brazil).
Git: github as acme-dev (dev@example.com)
Cloud: azure, aws
Identity: acme · CLAUDE_CONFIG_DIR=/home/me/.tentaqles/identities/acme/claude
Tools: aws, az, claude, gh. Other providers' CLIs are not on this terminal's PATH.

tentaqles doctor:
- [ok] all checks passed

Rules: tq blocks git commands and provider CLIs that would run under another identity (exit 2). Run `tentaqles doctor` for details.
```

| Line | From |
|---|---|
| `Client` | the manifest's `client` |
| `Language` | the manifest's `language` (English (United States) when it names none), with the instruction to write in it. The client's Claude `settings.json` also carries it as Claude Code's `language` setting (see [the manifest](manifest.md)) |
| `Git` | `git.provider`, `git.user` and `git.email`; left out when all three are empty |
| `Cloud` | `cloud.provider` then `cloud.also`; left out when there is no cloud |
| `Identity` | the client, and the `CLAUDE_CONFIG_DIR` its sessions must run with |
| `Tools` | the client's scope: the providers whose CLIs its terminal keeps (see [providers](providers.md)) |
| `tentaqles doctor` | the findings for this folder: `env-drift`, `hook-missing`, `git-email-drift`, `claude-config-drift`, each as `- [level] code: message (→ fix)`; `- [ok] all checks passed` when there are none. See [troubleshooting](../troubleshooting.md) |
| `Rules` | one line on what the PreToolUse hook blocks |

In a folder that belongs to no client it prints:

```text
Client: none (neutral folder: outside any base)

Rules: remote git commands and CLIs that use an account (gh, az, vercel, ...) are blocked here; cd into a client folder first.
```

It never fails: a session always starts. When tq cannot resolve the folder (a payload over 1 MiB, or a registry it
cannot read) it prints `Tentaqles: tq could not resolve this folder (<reason>)`. When tq is not installed, the script
prints that every shell command will be blocked and where to install it. Both exit 0.

## `pre-tool-use`

Runs before each `Bash` and `PowerShell` tool call; no other tool is checked. tq reads the command's text, resolves
the call's folder (`cwd` from the payload) to its client, gathers what it needs (the folder's doctor findings, the
effective `git config user.email` there, the client's scope and logins from the [provider catalog](providers.md), the
client of every folder the command steps into and, for a `gh` command only, the active `gh` user), and applies the
rules below in order. The first that matches denies.

### Rules

A command "runs" a program when the program's name comes at the start of the command line or right after a separator:
`&&`, `||`, `;`, `|`, `&`, a line break, `$(`, a backtick, `(`, `)`, `{` or `}`. So `cd app && gh pr create` and
`(az vm list)` run `gh` and `az`. The name is found in each of these spellings too:

- after variables: `AWS_PROFILE=x aws s3 ls`;
- with its path or a Windows suffix: `/usr/local/bin/aws`, `aws.exe`, `& "C:\...\aws.exe"`;
- after `time`, `timeout`, `sudo`, `env`, `nohup`, `xargs` and the like, or a word such as `if`, `then` or `do`;
- inside `sh -c`, `bash -c` (and `zsh`, `dash`, `ksh`, `fish`), `pwsh -Command`, `powershell -Command`, `cmd /c` and
  `iex`, up to three levels deep.

Text is not a command: what is quoted, a comment, a heredoc or here-string, a `case` pattern, an array or a hashtable
key. A file of the project named like a CLI (`./bin/stripe`) is not that CLI, except in `node_modules/.bin`.
`command -v aws` runs nothing. A call that only asks for help or a version (`vercel --version`, `vercel -v`,
`glab mr create --help`) is let through by `out-of-scope`, `other-client` and `login-drift`; `blocked-command` denies it
too. `gh`, the clouds of `wrong-cloud` and the entries of `blocked-command` are also matched in the plain text after a
separator, so `git commit -m "a | aws | b"` is denied in an Azure client.

An **account CLI** is `gh`, a cloud CLI (`az`, `aws`, `gcloud`, `gsutil`, `bq`, `doctl`), or any CLI the
[provider catalog](providers.md#catalog) lists under a provider's `match.executables`, except an AI agent's. As in the
terminal, a generic tool (`docker`, `terraform`, `npm`) and a name other programs use (`snow`, `fly`) are not.

| Rule | Denies | Message (after `BLOCKED [identity/<rule>]: `) |
|---|---|---|
| `blocked-command` | a command that runs an entry of the manifest's `blocked_commands`, `git.blocked_commands` or `cloud.blocked_commands` (an entry's trailing space is ignored, and it must match as whole words) | `Command '<entry>' is blocked by client manifest.` and the client |
| `wrong-cloud` | a command that runs a cloud CLI of a cloud other than `cloud.provider` and `cloud.also`. Only when `cloud.provider` is set and not `none`: for a client with no cloud, `out-of-scope` answers | `This workspace uses <clouds>, but you ran a <cloud> command ('<cli>').` |
| `neutral-remote` | in a folder that belongs to no client: a remote git command (`push`, `fetch`, `pull`, `clone`), or an account CLI. Local commands pass | `this folder belongs to no client (<why>); refusing a remote/cloud command with no identity.` and the fix, `tentaqles reach` |
| `other-client` | a git command that is not read-only, or an account CLI, in a folder of another client: after `cd`, `pushd` or `Set-Location` (`cd ../globex && git push`), or with `git -C`. The session's identity goes with it. A folder the text does not settle (`cd "$DIR"`), and `--git-dir`, are let through | `'<cli>' would run in a folder of client <other> with the identity of <client>.` and the folder |
| `out-of-scope` | a command that runs a CLI the client's terminal hides: one of a provider, an AI agent included, outside [the client's scope](providers.md#the-scope-and-the-path). `gh` is let through when the manifest names no `git.provider` | `'<cli>' is a CLI of <provider>, which client <client> does not use.` and the fix, adding it under `scope` in the manifest |
| `env-drift` | a git command that is not read-only, when the shell's `TQ_WS` is not the folder's client (a stale shell) | `shell identity (TQ_WS) does not match cwd; ...` |
| `claude-config-drift` | a remote command (a remote git command or an account CLI) when the session's `CLAUDE_CONFIG_DIR` is not the folder's client's, or is unset while `TQ_WS` names the client | `this Claude session is not running under the <client> identity dir (CLAUDE_CONFIG_DIR drift).` and the fix, `tentaqles run <client> -- claude` |
| `login-drift` | an account CLI whose login tentaqles keeps for the client (its `identities` and clouds) when the variable that holds its login (`GH_CONFIG_DIR`, `AZURE_CONFIG_DIR`, ... in the [catalog](providers.md#catalog)) is unset or not the client's: the CLI would run with another login. This is what a session started outside the client's terminal looks like | `'<cli>' would not use the login of <client>: <variable> is not set in this shell.` and the fix, `tentaqles run <client> -- <cli> ...` |
| `git-email-drift` | when the manifest sets `git.email`: a git command with an inline identity override (`-c user.email=...`, `-c user.name=...`, `--config-env=user.email=...` or `--config-env=user.name=...`), read-only or not | `inline git identity override (-c user.email/--config-env) is not allowed; identity is managed by tq` |
| `git-email-drift` | when the manifest sets `git.email`: a git command that is not read-only, when the effective `user.email` in the folder differs from it (case ignored) | `Git email mismatch.` with the expected and actual email |
| `gh-user` | a command that runs `gh`, when the active `gh` user differs from the client's (case ignored). The client's user is `git.user`, or, on a GitHub client (`git.provider` `github` or empty), `git.expected_user` when `git.user` is empty. The active user is looked up with `gh api user` in the hook's environment, which the command inherits, so a `GH_TOKEN` left in the shell counts, with a 4-second limit | `GitHub user mismatch.` with both users and the fix, `tentaqles login <client> gh`, or unsetting `GH_TOKEN` where the session started |

Read-only git is `status`, `log`, `diff`, `show`, `rev-parse`, `ls-files`, `blame`, `describe`, `shortlog`, `grep`,
`rev-list`, `merge-base`, `for-each-ref`, `show-ref`, `name-rev`, `cat-file`, `ls-tree`, `check-ignore`,
`count-objects`, `diff-tree`, `diff-index`, `diff-files`, `cherry`, `range-diff`, `show-branch`, `whatchanged`,
`check-attr`, `help`, `version` and `git --version`, and these forms: `branch` (listing, not `-d`, `-m`,
`--set-upstream-to` and the like), `remote` (`-v`, `show`, `get-url`), `tag` (listing), `config` (reading a value or
`--list`), `stash list` and `show`, `worktree list`, `reflog` (showing), `submodule status`, `notes list` and `show`, and
`symbolic-ref` with one name. A chain of git calls is read-only only when
every call in it is. Read-only git is never denied for a stale shell or a different email; an inline identity override
is denied even on it.

`env-drift` and `git-email-drift` look at a command that runs `git`. A remote git command counts wherever it
is: inside a quoted string, or inside `sh -c`, `bash -c` (and `zsh`, `dash`, `ksh`, `fish`), `pwsh -Command`,
`powershell -Command`, `cmd /c` and `iex` (`Invoke-Expression`), read up to three levels deep. A call nested deeper
than that is taken for a commit and a push.

### Answers

- **Allow:** exit 0, nothing printed.
- **Deny:** exit 2, the reason on stderr, which Claude Code shows to the model. The reason names what to do.
- `tentaqles claude-hook pre-tool-use --json` also prints `{"block": ..., "rule": ..., "reason": ...}` on stdout, for
  an allow too.

### Fail closed

A call tq cannot judge is denied as `BLOCKED [tq/guard-error]: <why>; tq denies a call it cannot judge. ...`, exit 2:

- the payload cannot be read: stdin fails, it is over 1 MiB, it is not valid UTF-8, or it is not valid JSON;
- tq cannot read its registry of clients folders (`~/.tentaqles/config.yaml`);
- the folder holds a client marker whose manifest cannot be read or is not valid;
- the decision panics;
- the decision takes longer than 5 seconds;
- the tq process is still running 6 seconds after it started (its own watchdog), or the command fails before it
  decides (an unknown flag, say);
- the script sees tq exit with anything other than 0 or 2, or stops it: `tq_hook.sh` stops tq at 8 seconds and kills
  it at 9. The two seconds after tq's watchdog leave room for a slow process start (Windows), so tq gives its own
  reason rather than a bare exit status;
- tq is not installed or cannot run: the script denies every shell command and says where to install it.

Every deadline is under the plugin's 15-second hook timeout, because Claude Code runs a call whose hook it killed.

A command with no `git` in it is decided without running git: the email lookup serves only the git rules.

### What it lets through

The hook reads text. It catches mistakes, not intent:

- a command spelled to hide what it runs: a variable, an alias, a function, a script file;
- an account CLI run by a program this page does not name (`npx wrangler deploy`, `find -exec`, `eval`), or in a script
  fed to a shell through a heredoc;
- a login chosen in the command itself (`GH_TOKEN=... gh`, `AWS_PROFILE=... aws`, `--profile`), and a `GH_TOKEN` of the
  shell under `tentaqles run`, which keeps it;
- an account CLI that is only in the manifest's `scope`: tentaqles keeps no login for it to compare;
- a generic tool (`terraform apply`, `kubectl`) or an ambiguous name (`snow`, `fly`), under any account;
- a `gh` command when the `gh` user lookup fails or times out: the call is allowed;
- any tool other than Bash and PowerShell: file edits, MCP tools, web fetches.

See the [threat model](../threat-model.md).

## Codex

The OpenAI Codex CLI runs the same check through `tentaqles codex-hook`. It uses the same rules, deadlines and
fail-closed paths as the Claude Code hook. For a client with codex in scope, tentaqles writes these two hooks into the
client's `config.toml` in its Codex home, and marks them trusted:

| Hook | Event | Matcher | Command |
|---|---|---|---|
| tentaqles session start | SessionStart | every session | `tentaqles codex-hook session-start` |
| tentaqles pre-tool-use | PreToolUse | `^Bash$` | `tentaqles codex-hook pre-tool-use` |

- **`session-start`** prints the same preamble as the Claude Code `session-start`. It never fails.
- **`pre-tool-use`** checks shell commands only. Codex reports PowerShell commands as Bash too, so both are checked.
  Every other tool call is allowed. The rules and messages are the ones in [`pre-tool-use`](#pre-tool-use) above.
- **Deny** is one JSON object on stdout, with exit 0. The reason also goes to stderr, for a person:

  ```json
  {"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"BLOCKED [identity/<rule>]: ..."}}
  ```

- **Allow** prints nothing and exits 0. Codex reads any other output as an allow, so the JSON object is the only deny.
- **Fail closed:** every error path of `pre-tool-use` answers with the deny object, exit 0: an unreadable payload, an
  unreadable manifest, a panic, a missed deadline, a tq that cannot start. tq never allows a call it failed to judge.
  A hook that does not run at all (its binary is gone, or it crashes outside tq) gives Codex no answer, and Codex then
  allows the call. `tentaqles run` checks that the hooks are in place; see the [threat model](../threat-model.md).

## The plugin is required

`tentaqles run <client> -- claude` refuses to start a session, with the reason and the lines that fix it, when:

- the client has no `claude` identity (no Claude config to guard);
- the client's `settings.json` cannot be read or is not JSON;
- `disableAllHooks` is set in it;
- the tentaqles plugin is not installed for the client;
- it is installed but not enabled (`enabledPlugins` in the client's `settings.json`);
- the plugin's `hooks/hooks.json` cannot be read, or has no PreToolUse hook that runs `tq_hook.sh pre-tool-use` for
  both Bash and PowerShell (the fix is a fresh install);
- a project settings file sets `disableAllHooks`, or sets `tentaqles@tentaqles` to anything but `true` under
  `enabledPlugins`, or cannot be read as JSON. tq reads `.claude/settings.json` and `.claude/settings.local.json` in
  the folder the session starts in and in every folder above it up to the client's folder, as Claude Code does,
  following links and junctions;
- the folder the session starts in cannot be resolved.

Only a session is checked: `claude` subcommands (`claude plugin install ...`), `--help` and `--version` run without
it, so the fix lines themselves can run.

`tentaqles doctor` reports the same state as `guard-hook-missing`, with two differences: it checks the project
settings of the client's folder only (not of its subfolders), and it skips a client with no `claude` identity. See
`tentaqles doctor` in [commands](commands.md).
