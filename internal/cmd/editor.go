package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tentaqles/tentaqles/internal/registry"
	"github.com/tentaqles/tentaqles/internal/resolve"
)

// The Claude Code extension of VS Code can start Claude through another program: its setting
// claudeCode.claudeProcessWrapper is the path of that program, which gets the path of the bundled
// claude as its first argument and claude's own arguments after it. The setting takes a path and no
// arguments, so it names the tentaqles binary itself, and a first argument that is the full path of
// a claude is what says "started by an editor". No command of tentaqles is an absolute path.

// editorLaunch reports whether args are an editor's: the full path of a claude, then its arguments.
func editorLaunch(args []string) bool {
	return len(args) > 0 && filepath.IsAbs(args[0]) && agentProg(args[0]) == "claude"
}

// runEditor starts the claude an editor names, as the client of the folder the editor has open (the
// working folder): the same environment, PATH and guard check as `tentaqles run . -- claude`. It adds
// no permission flag: the editor has its own permission modes and prompts.
//
// What the editor passes in its environment does not choose the client. Where the folder cannot say
// which client it is, it refuses instead of letting claude use the developer's own login: a client
// folder whose manifest can't be read, and a sign-in or sign-out run from the home folder.
func runEditor(args []string) error {
	cfg, err := registry.Load()
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("claude won't start: the open folder can't be read: %v", err)
	}
	res := resolve.Resolve(cwd, cfg)
	if res.Unreadable {
		return fmt.Errorf("claude won't start in %s: %s\n  fix: tentaqles doctor", cwd, res.Reason)
	}
	if res.Workspace == nil && changesLogin(args[1:]) && isHome(cwd) {
		return errors.New("the editor ran this from your home folder, which doesn't say which client it is for\n" +
			"  fix: run it in the client's terminal: tentaqles login <client> claude, or claude auth logout")
	}
	return launch{ws: res.Workspace, name: args[0], args: args[1:], editor: true}.run()
}

// changesLogin reports claude's auth login and auth logout. The extension runs a gateway sign-in, and
// the sign-out of a folder that isn't trusted, from the home folder instead of the open one.
func changesLogin(args []string) bool {
	for i, a := range args {
		if a == "auth" && i+1 < len(args) {
			return args[i+1] == "login" || args[i+1] == "logout"
		}
	}
	return false
}

// isHome reports whether dir is the user's home folder.
func isHome(dir string) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	a, errA := os.Stat(dir)
	b, errB := os.Stat(home)
	return errA == nil && errB == nil && os.SameFile(a, b)
}
