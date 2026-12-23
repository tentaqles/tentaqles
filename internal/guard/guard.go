// Package guard decides whether a shell command Claude wants to run is allowed
// in the current workspace. It is pure: callers gather every fact first.
//
// Command splitting/prefix-matching here is defense-in-depth string
// heuristics, not a shell parser: it recognizes common separators
// (&& || ; | newline/CR) and common command-substitution/grouping openers
// ($( ` ( { ) } ) so an obvious wrapper like "(git push)" or "$(gh api user)"
// doesn't slip past the guard, but it makes no attempt to fully parse shell
// quoting, escaping, or nesting.
package guard

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Input is everything Decide needs; callers do all I/O.
type Input struct {
	Command        string   // the Bash command Claude wants to run
	Client         string   // manifest.Client ("" when no workspace)
	Neutral        bool     // cwd resolves to no client
	NeutralReason  string   // resolve.Result.Reason when Neutral
	Blocked        []string // effective blocked-command list (manifest union)
	CloudProvider  string   // "azure"|"aws"|"gcp"|"digitalocean"|"" (lowercased)
	ExtraClouds    []string // further providers the manifest allows (cloud.also)
	ExpectedEmail  string   // manifest.Git.Email
	ActualEmail    string   // effective `git config user.email` in cwd ("" if unknown)
	ExpectedGHUser string   // manifest.Git.User (or ExpectedUser)
	ActualGHUser   string   // from `gh api user --jq .login` ("" if unknown / not run)
	Findings       []string // doctor codes for cwd: "env-drift","git-email-drift","claude-config-drift",...

	// OutOfScope maps each CLI the client does not use (BaseName spelling) to its provider's name.
	OutOfScope map[string]string
	// CLIs maps each catalog CLI that logs in to an account to its provider's name.
	CLIs map[string]string
	// LoginDrift maps each CLI of the client that this shell would run with another login to why,
	// e.g. "gh" -> "GH_CONFIG_DIR is not set".
	LoginDrift map[string]string
	// DirClients maps each folder of Dirs(Command) that belongs to a client other than Client to
	// that client's name.
	DirClients map[string]string
}

// Decision is the outcome of Decide.
type Decision struct {
	Block  bool
	Rule   string // "blocked-command"|"wrong-cloud"|"neutral-remote"|"git-email-drift"|"gh-user"|"env-drift"|"claude-config-drift"|""
	Reason string // multi-line message for stderr (starts with "BLOCKED [identity/<rule>]: ")
}

// Category is the category every rule of Decide belongs to: the manifest's blocked commands and
// identity drift are both identity rules.
const Category = "identity"

// sepPattern is the single shared definition of what separates one shell
// "segment" from another for our purposes: the classic command separators
// (&& || ; | &), line breaks, and the common command-substitution/grouping
// tokens ($( ` ( { ) }) that can otherwise hide a command from a naive
// prefix check. StartsWith and the git segment splitter both use this so
// they never drift apart. `&&` is listed before the single `&` so the
// two-character form wins the alternation; the single `&` (background
// operator) is a separator too, otherwise `sleep 0 & git push` would hide
// the push from a naive prefix check.
const sepPattern = `&&|\|\||;|\||&|\n|\r|\$\(|` + "`" + `|\(|\)|\{|\}`

var sepRegexp = regexp.MustCompile(sepPattern)

// startsWithCache memoizes the compiled per-prefix regexp built by
// StartsWith: the set of distinct prefixes in a process (manifest blocked
// commands, cloud CLI names, "git", "gh") is small and fixed, so a cache
// avoids recompiling the same pattern on every call.
var startsWithCache sync.Map // map[string]*regexp.Regexp

// StartsWith reports whether command starts with prefix as a whole word, at the
// start of the command or after a separator (see sepPattern). Port of the
// Python _command_starts_with, extended to also treat command substitution
// and grouping openers as separators.
func StartsWith(command, prefix string) bool {
	// TrimSpace(prefix): callers pass manifest entries like "gh " (trailing
	// space) meant to match "gh pr list" etc. Since matching is now
	// whole-word (not substring), the trailing space in the source data
	// would otherwise require a literal double space in the command; trim
	// it here so "gh " still matches "gh pr list".
	key := strings.TrimSpace(prefix)
	var re *regexp.Regexp
	if v, ok := startsWithCache.Load(key); ok {
		re = v.(*regexp.Regexp)
	} else {
		re = regexp.MustCompile(`(?:^|` + sepPattern + `)\s*` + regexp.QuoteMeta(key) + `(?:\s|$)`)
		startsWithCache.Store(key, re)
	}
	return re.MatchString(command)
}

// cloudList names a workspace's allowed clouds for a block message: the
// primary provider, then any extras from cloud.also.
func cloudList(primary string, extra []string) string {
	out := []string{primary}
	for _, x := range extra {
		if x = strings.ToLower(strings.TrimSpace(x)); x != "" && x != primary {
			out = append(out, x)
		}
	}
	return strings.Join(out, " + ")
}

// CloudCLIs maps cloud CLI binary names to the provider they belong to.
func CloudCLIs() map[string]string {
	return map[string]string{"az": "azure", "aws": "aws", "gcloud": "gcp", "gsutil": "gcp", "bq": "gcp", "doctl": "digitalocean"}
}

// IsGit reports whether command invokes git.
func IsGit(c string) bool { return StartsWith(c, "git") }

// readOnlySub are the git sub-commands that write no history, no setting and no file of the
// repository, and reach no remote. readOnlyForms reads the arguments of the ones that can do both.
var readOnlySub = map[string]bool{"status": true, "log": true, "diff": true, "show": true, "rev-parse": true,
	"ls-files": true, "blame": true, "describe": true, "shortlog": true, "grep": true, "rev-list": true,
	"merge-base": true, "for-each-ref": true, "show-ref": true, "name-rev": true, "cat-file": true, "ls-tree": true,
	"check-ignore": true, "count-objects": true, "help": true, "version": true, "diff-tree": true, "diff-index": true,
	"diff-files": true, "cherry": true, "range-diff": true, "show-branch": true, "whatchanged": true, "check-attr": true}

var readOnlyForms = map[string]func(args []string) bool{
	"branch":   readOnlyBranch,
	"remote":   func(a []string) bool { return len(a) == 0 || a[0] == "-v" || a[0] == "show" || a[0] == "get-url" },
	"stash":    func(a []string) bool { return len(a) > 0 && (a[0] == "list" || a[0] == "show") },
	"worktree": func(a []string) bool { return len(a) > 0 && a[0] == "list" },
	"reflog": func(a []string) bool {
		return len(a) == 0 || !slices.Contains([]string{"expire", "delete", "drop", "exists", "write"}, a[0])
	},
	"submodule":    func(a []string) bool { return len(a) > 0 && a[0] == "status" },
	"notes":        func(a []string) bool { return len(a) > 0 && (a[0] == "show" || a[0] == "list") },
	"symbolic-ref": readOnlySymbolicRef,
	"tag":          readOnlyTag,
	"config":       readOnlyConfig,
}

// readOnlySymbolicRef: git symbolic-ref reads with one name, and sets it with two.
func readOnlySymbolicRef(args []string) bool {
	names := 0
	for _, a := range args {
		switch {
		case !strings.HasPrefix(a, "-"):
			names++
		case a != "--short" && a != "-q" && a != "--quiet":
			return false
		}
	}
	return names == 1
}

func readOnlyBranch(args []string) bool {
	pos, list := 0, false
	for _, a := range args {
		name, _, _ := strings.Cut(a, "=")
		switch name {
		case "-l", "--list", "--contains", "--no-contains", "--merged", "--no-merged", "--points-at":
			list = true
		case "-d", "-D", "-m", "-M", "-c", "-C", "-f", "--delete", "--move", "--copy", "--force", "--set-upstream-to", "-u", "--unset-upstream", "--edit-description", "-Dq", "-dq", "-qD", "-qd":
			return false
		}
		if !strings.HasPrefix(a, "-") {
			pos++
		}
	}
	return list || pos <= 1
}

var listLines = regexp.MustCompile(`^-n[0-9]*$`)

// readOnlyTag: git tag lists when it has no name, or an option that only a listing takes. An
// option it does not know is a write.
func readOnlyTag(args []string) bool {
	list, names := false, 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, _, attached := strings.Cut(a, "=")
		switch {
		case !strings.HasPrefix(a, "-"):
			names++
		case name == "-l", name == "--list", name == "--contains", name == "--no-contains", name == "--merged",
			name == "--no-merged", name == "--points-at", listLines.MatchString(name):
			list = true
		case name == "--sort", name == "--format":
			if !attached {
				i++ // its value
			}
		case name == "--column", name == "--no-column", name == "-i", name == "--ignore-case":
		default:
			return false
		}
	}
	return list || names == 0
}

// readOnlyConfig: git config reads with get, list or one name alone. An option it does not know
// is a write.
func readOnlyConfig(args []string) bool {
	read, pos := false, []string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, _, attached := strings.Cut(a, "=")
		switch {
		case !strings.HasPrefix(a, "-") || len(pos) > 0 && pos[0] != "get" && pos[0] != "list":
			pos = append(pos, a) // after the name git takes any word as the value
		case len(pos) > 0 && (name == "--all" || name == "--regexp" || name == "--value" || name == "--url"):
		case name == "--get", name == "--get-all", name == "--get-regexp", name == "--get-urlmatch", name == "-l", name == "--list":
			read = true
		case name == "-f", name == "--file", name == "--blob", name == "--type", name == "--default":
			if !attached {
				i++ // its value
			}
		case name == "--global", name == "--local", name == "--system", name == "--worktree", name == "--show-origin",
			name == "--show-scope", name == "--name-only", name == "-z", name == "--null", name == "--includes",
			name == "--no-includes", name == "--bool", name == "--int", name == "--path":
		default:
			return false
		}
	}
	return read || len(pos) == 1 && pos[0] != "edit" || len(pos) > 1 && (pos[0] == "get" || pos[0] == "list")
}

type gitInvocation struct {
	GitInvocation
	start int // byte offset of the segment in the command
}

// strictSegments are the git calls Decide judges: every one except the
// loose safety-net matches.
func strictSegments(c string) []gitInvocation {
	var out []gitInvocation
	for _, s := range gitSegments(c) {
		if !s.Loose {
			out = append(out, s)
		}
	}
	return out
}

func isReadOnlySegment(sub string, rest []string) bool {
	if form, ok := readOnlyForms[sub]; ok {
		return form(rest)
	}
	return readOnlySub[sub]
}

var redirectRe = regexp.MustCompile(`^[0-9&*]*(?:>>?|<)(.*)$`)

// dropRedirects returns args without the shell's redirections (2>/dev/null, > tags.txt).
func dropRedirects(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		m := redirectRe.FindStringSubmatch(args[i])
		if m == nil {
			out = append(out, args[i])
		} else if m[1] == "" {
			i++ // the file is the next word
		}
	}
	return out
}

// IsReadOnlyGit reports whether command is a git invocation known to be
// read-only. A command with multiple chained git invocations is read-only
// only if EVERY git segment in it is read-only.
func IsReadOnlyGit(c string) bool {
	segs := strictSegments(c)
	if len(segs) == 0 {
		return false
	}
	for _, s := range segs {
		if !isReadOnlySegment(s.Sub, dropRedirects(s.Args)) {
			return false
		}
	}
	return true
}

// IsRemoteMutation reports whether command touches a remote: git push/fetch/pull/clone
// (in ANY chained git segment), any gh invocation, or any cloud CLI invocation.
func IsRemoteMutation(c string) bool { return isRemote(c, shellCalls(c)) }

func isRemote(c string, calls []call) bool {
	if StartsWith(c, "gh") {
		return true
	}
	for cli := range CloudCLIs() {
		if StartsWith(c, cli) {
			return true
		}
	}
	for _, s := range strictSegments(c) {
		if reachesRemote(s.Sub) {
			return true
		}
	}
	return slices.ContainsFunc(calls, func(x call) bool { return x.uses(nil) || reachesRemote(x.Git.Sub) })
}

func reachesRemote(sub string) bool {
	return sub == "push" || sub == "fetch" || sub == "pull" || sub == "clone"
}

// isIdentityAssign reports whether a git -c/--config-env assignment sets the
// committer identity (user.email / user.name).
func isIdentityAssign(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "user.email=") || strings.HasPrefix(l, "user.name=")
}

// HasInlineIdentityOverride reports whether any git invocation in command
// carries an inline identity override: `-c user.email=...`, `-c user.name=...`
// or `--config-env=user.email=...` / `--config-env=user.name=...`. Such a
// command supplies its own identity for that one invocation, so comparing the
// configured email tells us nothing - tq blocks it outright instead.
func HasInlineIdentityOverride(c string) bool {
	for _, seg := range sepRegexp.Split(c, -1) {
		f := strings.Fields(seg)
		if len(f) == 0 || f[0] != "git" {
			continue
		}
		for i := 1; i < len(f); i++ {
			a := f[i]
			if a == "-c" && i+1 < len(f) && isIdentityAssign(f[i+1]) {
				return true
			}
			if rest, ok := strings.CutPrefix(a, "--config-env="); ok && isIdentityAssign(rest) {
				return true
			}
		}
	}
	for _, inv := range gitSegments(c) {
		for _, kv := range inv.Configs {
			if isIdentityAssign(kv) {
				return true
			}
		}
	}
	return false
}

func has(fs []string, code string) bool {
	for _, f := range fs {
		if f == code {
			return true
		}
	}
	return false
}

// Decide applies the rules in this order, and the first that matches denies:
// blocked-command -> wrong-cloud -> neutral-remote -> other-client (git that is not read-only, or an
// account's CLI, in another client's folder) -> out-of-scope (a CLI of a provider the client does
// not use) -> env-drift (git that is not read-only) ->
// claude-config-drift (a remote command: git push/fetch/pull/clone, or an account's CLI) ->
// login-drift (a CLI this shell would run with another login than the client's) ->
// git-email-drift (inline -c user.email/user.name or --config-env override on any git, or
// git that is not read-only with both emails known) ->
// gh-user (gh only, both users known).
// A call that only prints help or a version is exempt from every rule that reads calls.
func Decide(in Input) Decision {
	block := func(rule, msg string) Decision {
		return Decision{Block: true, Rule: rule, Reason: "BLOCKED [" + Category + "/" + rule + "]: " + msg}
	}
	client := in.Client
	if client == "" {
		client = "unknown"
	}
	calls := shellCalls(in.Command)
	for _, b := range in.Blocked {
		if strings.TrimSpace(b) == "" {
			continue
		}
		if StartsWith(in.Command, b) || startsCall(calls, b) {
			return block("blocked-command", fmt.Sprintf("Command '%s' is blocked by client manifest.\n  Client: %s", b, client))
		}
	}
	if p := strings.ToLower(in.CloudProvider); p != "" && p != "none" {
		allowed := map[string]bool{p: true}
		for _, x := range in.ExtraClouds {
			allowed[strings.ToLower(strings.TrimSpace(x))] = true
		}
		for cli, prov := range CloudCLIs() {
			if !allowed[prov] && (StartsWith(in.Command, cli) || runs(calls, cli)) {
				return block("wrong-cloud", fmt.Sprintf("This workspace uses %s, but you ran a %s command ('%s').\n  Client: %s", cloudList(p, in.ExtraClouds), prov, cli, client))
			}
		}
	}
	account := func(c call) bool { return c.uses(in.CLIs) }
	remote := isRemote(in.Command, calls) || slices.ContainsFunc(calls, account)
	if in.Neutral {
		if remote {
			return block("neutral-remote", fmt.Sprintf("this folder belongs to no client (%s); refusing a remote/cloud command with no identity.\n  Fix: cd into a client folder, or make this one a client: tentaqles reach", in.NeutralReason))
		}
		return Decision{}
	}
	for _, c := range calls {
		if other := in.DirClients[c.Dir]; other != "" && !c.DirUnknown && (account(c) || c.Name == "git" && !c.Local) {
			return block("other-client", fmt.Sprintf("'%s' would run in a folder of client %s with the identity of %s.\n  Folder: %s\n  Fix: do it in a session of its own, started in that folder", c.Name, other, client, c.Dir))
		}
	}
	for _, c := range calls {
		if prov := in.OutOfScope[c.Name]; prov != "" && !c.Local {
			return block("out-of-scope", fmt.Sprintf("'%s' is a CLI of %s, which client %s does not use.\n  Fix: use this client's own tools. If it does use %s, a person adds it under `scope` in the client's manifest", c.Name, prov, client, prov))
		}
	}
	git := IsGit(in.Command) || slices.ContainsFunc(calls, func(c call) bool { return c.Name == "git" })
	// Read-only git (status/log/diff/...) is exempt from the identity rules:
	// it neither writes history nor touches a remote, so a stale shell is no
	// reason to refuse it. Mutating git stays blocked.
	readOnlyGit := git && readsGit(in.Command, calls)
	if git && !readOnlyGit && has(in.Findings, "env-drift") {
		return block("env-drift", "shell identity (TQ_WS) does not match cwd; open a new shell or run: eval \"$(tentaqles env --shell <shell>)\"")
	}
	if remote && has(in.Findings, "claude-config-drift") {
		return block("claude-config-drift", fmt.Sprintf("this Claude session is not running under the %s identity dir (CLAUDE_CONFIG_DIR drift).\n  Fix: start Claude from a tq-activated shell in the workspace, or: tentaqles run %s -- claude", client, client))
	}
	for _, c := range calls {
		if why := in.LoginDrift[c.Name]; why != "" && !c.Local {
			return block("login-drift", fmt.Sprintf("'%s' would not use the login of %s: %s in this shell.\n  Fix: tentaqles run %s -- %s ..., or start the session from a new terminal in the client's folder", c.Name, client, why, client, c.Name))
		}
	}
	if git && in.ExpectedEmail != "" && (HasInlineIdentityOverride(in.Command) ||
		slices.ContainsFunc(calls, func(c call) bool { return slices.ContainsFunc(c.Git.Configs, isIdentityAssign) })) {
		return block("git-email-drift", "inline git identity override (-c user.email/--config-env) is not allowed; identity is managed by tq")
	}
	if git && !readOnlyGit && in.ExpectedEmail != "" && in.ActualEmail != "" && !strings.EqualFold(in.ExpectedEmail, in.ActualEmail) {
		return block("git-email-drift", fmt.Sprintf("Git email mismatch.\n  Expected: %s\n  Actual:   %s\n  Fix: tentaqles doctor (the client folder sets it; do not set user.email by hand)", in.ExpectedEmail, in.ActualEmail))
	}
	if (StartsWith(in.Command, "gh") || runs(calls, "gh")) && in.ExpectedGHUser != "" && in.ActualGHUser != "" && !strings.EqualFold(in.ExpectedGHUser, in.ActualGHUser) {
		return block("gh-user", fmt.Sprintf("GitHub user mismatch.\n  Expected: %s\n  Actual:   %s\n  Fix: tentaqles login %s gh. If GH_TOKEN or GITHUB_TOKEN is set where this session started, unset it there: gh uses it first", in.ExpectedGHUser, in.ActualGHUser, client))
	}
	return Decision{}
}

// readsGit reports a command whose every git call only reads. Both readers must agree; the older one
// may find none, as in git --version or git -C "$(pwd)" status.
func readsGit(command string, calls []call) bool {
	found := false
	for _, c := range calls {
		if c.Name == "git" {
			if !c.Local {
				return false
			}
			found = true
		}
	}
	return IsReadOnlyGit(command) || found && len(strictSegments(command)) == 0
}

// GitInvocation is one git call found in a command: its sub-command (after
// global flags such as -C/-c) and the arguments that follow it, plus what
// decides the directory it acts on (see Dir).
type GitInvocation struct {
	Sub     string
	Args    []string
	Dirs    []string // every -C value, in order
	Configs []string // every -c / --config-env value
	// GitDirOverride: --git-dir, --work-tree, GIT_DIR= or GIT_WORK_TREE= is set.
	GitDirOverride bool
	// Hidden: found only inside a quoted string or a nested shell, so its
	// arguments and directory are not reliable.
	Hidden bool
	// Base is the directory of a leading `cd <dir>` (the command's first
	// segment), "" when there is none.
	Base string
	// BaseUnknown: another cd-like step runs before this call.
	BaseUnknown bool
	// Loose: the safety net found the word git in a command that is not a
	// git call (see looseGit). Hidden is set too. The rules in Decide
	// ignore it: it is too loose to judge.
	Loose    bool
	envChdir bool
}
