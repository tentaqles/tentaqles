package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/tentaqles/tentaqles/internal/envplan"
	"github.com/tentaqles/tentaqles/internal/guard"
	"github.com/tentaqles/tentaqles/internal/providers"
	"github.com/tentaqles/tentaqles/internal/registry"
	"github.com/tentaqles/tentaqles/internal/resolve"
)

// addCatalogFacts fills the facts of in that come from the provider catalog and from the folders
// the command works in: the same lists the client's terminal hides and sets, so the hook and the
// terminal agree on what is the client's. ws is nil in a neutral folder.
func addCatalogFacts(in *guard.Input, cfg *registry.Config, cwd string, ws *resolve.Workspace) {
	known, account := catalogCLIs()
	in.CLIs = account
	if ws == nil {
		return
	}
	in.DirClients = dirClients(cfg, cwd, ws.Name, guard.Dirs(in.Command, account))
	if slices.ContainsFunc(guard.Programs(in.Command), func(p string) bool { return known[p] }) {
		// only for a command that runs a catalog CLI: compiling the scope reads the whole catalog
		in.OutOfScope = outOfScopeCLIs(ws)
		in.LoginDrift = loginDrift(ws, os.LookupEnv)
	}
}

// catalogCLIs returns every CLI name the catalog gives a provider, and the ones that use an
// account of it, with the provider's name. An AI agent is no account CLI: a person may run one
// outside every client. A name other programs use too is in neither (AmbiguousExecutable), and
// neither is a generic tool (docker, terraform), which its provider does not claim.
func catalogCLIs() (known map[string]bool, account map[string]string) {
	known, account = map[string]bool{}, map[string]string{}
	for _, p := range providers.MustLoad().All() {
		for _, e := range p.Match.Executables {
			n := guard.BaseName(e)
			if providers.AmbiguousExecutable(n) {
				continue
			}
			known[n] = true
			if p.Category != "agent" {
				account[n] = p.Name
			}
		}
	}
	return known, account
}

// outOfScopeCLIs is what the client's terminal hides (envplan.Layer), with each provider's name.
func outOfScopeCLIs(ws *resolve.Workspace) map[string]string {
	out := map[string]string{}
	for exe, id := range envplan.LayerFor(ws).OutOfScope() {
		if id == "gh" && strings.TrimSpace(ws.Manifest.Git.Provider) == "" {
			continue // a manifest that names no git host may be on GitHub, as the gh-user rule reads it
		}
		out[exe] = id
		if p, ok := providers.MustLoad().Get(id); ok {
			out[exe] = p.Name
		}
	}
	return out
}

// loginDrift returns the client's CLIs whose config home this environment does not point at the
// client's, with why: the CLI would run with whatever login it finds instead. env is the hook's
// own environment, which the command inherits too. Agents are left to the claude-config-drift
// rule and the session gate, and a generic tool (npm, kubectl) to the project.
func loginDrift(ws *resolve.Workspace, env func(string) (string, bool)) map[string]string {
	out := map[string]string{}
	desired := envplan.Desired(ws)
	for _, id := range ws.Manifest.IdentityNames() {
		p, ok := providers.MustLoad().Get(id)
		if !ok || p.CLI == nil || p.Category == "agent" || p.GenericTool() {
			continue
		}
		why := ""
		for k := range p.Identity.Env {
			got, set := env(k)
			switch {
			case got == "" && desired[k] == "", set && registry.SamePath(got, desired[k]):
				continue
			case set && got != "":
				k = fmt.Sprintf("%s is %s", k, got)
			default:
				k += " is not set"
			}
			if why == "" || k < why { // the first by name: map order is random
				why = k
			}
		}
		if why == "" {
			continue
		}
		if !providers.AmbiguousExecutable(p.CLI.Command) {
			out[guard.BaseName(p.CLI.Command)] = why
		}
		for _, e := range p.Match.Executables {
			if !providers.AmbiguousExecutable(e) {
				out[guard.BaseName(e)] = why
			}
		}
	}
	return out
}

// dirClients returns the folders of dirs (as a command run in cwd writes them) that belong to a
// client other than client, with that client's name.
func dirClients(cfg *registry.Config, cwd, client string, dirs []string) map[string]string {
	out := map[string]string{}
	for _, d := range dirs {
		abs := commandDir(cwd, d)
		if abs == "" {
			continue
		}
		// Name is set for a folder whose manifest cannot be read too: it is still not client's.
		if r := resolve.Resolve(abs, cfg); (r.Workspace != nil || r.Unreadable) && !strings.EqualFold(r.Name, client) {
			out[d] = r.Name
		}
	}
	return out
}

// msysDrive is a drive as Git Bash writes it: /c/clients.
var msysDrive = regexp.MustCompile(`^/([A-Za-z])(/|$)`)

// commandDir is the folder dir names for a command that runs in cwd, "" when tq cannot tell.
func commandDir(cwd, dir string) string {
	if dir == "~" || strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return filepath.Join(home, dir[1:])
	}
	if strings.HasPrefix(dir, "~") {
		return "" // another user's home
	}
	if runtime.GOOS == "windows" {
		if m := msysDrive.FindStringSubmatch(dir); m != nil {
			dir = m[1] + ":/" + dir[len(m[0]):]
		} else if strings.HasPrefix(dir, "/") {
			return "" // a folder of Git Bash's own tree (/tmp)
		} else if strings.HasPrefix(dir, `\`) && !strings.HasPrefix(dir, `\\`) {
			dir = filepath.VolumeName(cwd) + dir
		}
	}
	if filepath.IsAbs(dir) {
		return filepath.Clean(dir)
	}
	return filepath.Join(cwd, dir)
}
