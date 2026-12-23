package guard

import (
	"slices"
	"strings"
)

// call is one program a command line runs: the word that names it, found past variable
// assignments (AWS_PROFILE=x aws), wrappers (time, sudo, xargs) and up to three nested shells
// (bash -c "..."). Quoted text, heredoc bodies and here-strings are data, never a call.
type call struct {
	Name string // BaseName of the command word
	Args []string
	// Dir is the folder the program works in, as the command writes it: the cd steps before it,
	// then git's -C. "" is the folder the command starts in.
	Dir string
	// DirUnknown: a step that the text alone does not settle (a variable, cd with no folder).
	DirUnknown bool
	// Local: it uses no account and changes nothing: help, a version, or read-only git.
	Local bool
	// Git is what a git call does, zero for another program and for git --version.
	Git GitInvocation
}

// uses reports a call that uses an account: gh, a cloud CLI, or a CLI of clis (Input.CLIs).
func (c call) uses(clis map[string]string) bool {
	return !c.Local && (c.Name == "gh" || CloudCLIs()[c.Name] != "" || clis[c.Name] != "")
}

// maxShellDepth is how many shells inside shells are read.
const maxShellDepth = 3

// shellCalls returns the calls of command, in order.
func shellCalls(command string) []call { return callsIn(command, workDir{}, 0) }

// Dirs returns each folder, as written, other than the starting one, where command runs git that is
// not read-only or a CLI that uses an account (clis is Input.CLIs). The caller resolves them to
// clients (Input.DirClients), which costs time for each.
func Dirs(command string, clis map[string]string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range shellCalls(command) {
		if c.Dir != "" && !c.DirUnknown && !seen[c.Dir] && (c.uses(clis) || c.Name == "git" && !c.Local) {
			seen[c.Dir] = true
			out = append(out, c.Dir)
		}
	}
	return out
}

// Programs returns the BaseName of each program command runs.
func Programs(command string) []string {
	var out []string
	for _, c := range shellCalls(command) {
		out = append(out, c.Name)
	}
	return out
}

// Runs reports whether command runs the program name, however it is spelled.
func Runs(command, name string) bool {
	return StartsWith(command, name) || runs(shellCalls(command), name)
}

// runs reports a call of name that is not Local.
func runs(calls []call, name string) bool {
	for _, c := range calls {
		if c.Name == name && !c.Local {
			return true
		}
	}
	return false
}

// startsCall reports whether a call is prefix (a manifest's blocked command) by whole words.
func startsCall(calls []call, prefix string) bool {
	want := strings.Fields(prefix)
	if len(want) == 0 {
		return false
	}
	for _, c := range calls {
		if c.Name != strings.ToLower(want[0]) {
			continue
		}
		if startsWords(c.Args, want[1:]) || c.Git.Sub != "" && startsWords(append([]string{c.Git.Sub}, c.Git.Args...), want[1:]) {
			return true // the second: git -C . push is git push
		}
	}
	return false
}

func startsWords(args, want []string) bool {
	return len(args) >= len(want) && slices.Equal(args[:len(want)], want)
}

// place is a folder as a command writes it.
type place struct {
	dir     string
	unknown bool
}

// maxDir is longer than any folder a system accepts: a longer one is not a folder.
const maxDir = 4096

// join is the place one step (a cd's folder, a -C value) away from p.
func (p place) join(step string) place {
	switch {
	case step == "" || strings.ContainsAny(step, "$`*?%") || len(p.dir)+len(step) > maxDir:
		return place{unknown: true} // set when the command runs, or no folder at all
	case absStep(step):
		return place{dir: step}
	case p.unknown || p.dir == "":
		return place{dir: step, unknown: p.unknown}
	}
	return place{dir: strings.TrimRight(p.dir, `/\`) + "/" + step}
}

// absStep reports a folder that does not depend on the current one: /x, \x, ~ or C:\x.
func absStep(s string) bool {
	return s[0] == '/' || s[0] == '\\' || s[0] == '~' || len(s) > 1 && s[1] == ':'
}

// workDir follows the current folder through cd, cd -, pushd and popd.
type workDir struct {
	place
	prev   place
	pushed []place
}

func (d *workDir) cd(words []string) {
	from := d.place
	switch verb := strings.ToLower(words[0]); {
	case verb == "popd" || verb == "pop-location":
		if n := len(d.pushed); n > 0 {
			d.place, d.pushed = d.pushed[n-1], d.pushed[:n-1]
		} else {
			d.place = place{unknown: true}
		}
	case len(words) == 2 && words[1] == "-":
		d.place = d.prev
	default:
		dir, _ := cdTarget(words)
		if verb == "pushd" || verb == "push-location" {
			// a copy: a subshell's workDir shares the slice
			d.pushed = append(append([]place{}, d.pushed...), from)
		}
		d.place = from.join(dir)
	}
	d.prev = from
}

// asksForHelp reports arguments that only print help or a version.
func asksForHelp(args []string) bool {
	for i, a := range args {
		switch a {
		case "--help":
			return true
		case "--version", "version", "help":
			if i == 0 {
				return true
			}
		case "-v", "-V": // with more words, it is verbose
			if len(args) == 1 {
				return true
			}
		case "-h": // with more after it, it may be a host
			if i == len(args)-1 {
				return true
			}
		}
	}
	return false
}
