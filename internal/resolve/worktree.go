package resolve

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tentaqles/tentaqles/internal/registry"
)

// gitFileMax bounds the three small files read below; git writes one short line in each.
const gitFileMax = 4096

// worktreeRepo is the git directory of the repository that cwd is a linked worktree of (the
// repository's own .git, git's "common dir"), or "" when cwd is not inside a linked worktree.
//
// A tool that keeps its worktrees outside the clients folders (git worktree add <elsewhere>)
// still works on the client's repository, so the worktree is that client's. It is read from the
// files git itself writes, with no git process: the worktree's .git file names its entry under
// <repo>/.git/worktrees/, and that entry's gitdir file names the worktree's .git file back. Both
// directions must agree: a .git file dropped in some folder that merely points at a client's
// repository is not listed by that repository, and lends the folder nothing.
func worktreeRepo(cwd string) string {
	dir, err := registry.Normalize(cwd)
	if err != nil {
		return ""
	}
	for {
		p := filepath.Join(dir, ".git")
		if fi, err := os.Lstat(p); err == nil {
			// A .git directory is a repository of its own, not a linked worktree.
			if !fi.Mode().IsRegular() {
				return ""
			}
			return linkedRepo(p)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// linkedRepo reads a worktree's .git file and returns the repository's git directory when the
// repository lists that worktree, or "".
func linkedRepo(gitFile string) string {
	line := readLine(gitFile)
	rest, ok := strings.CutPrefix(line, "gitdir:")
	if !ok {
		return ""
	}
	admin := absFrom(filepath.Dir(gitFile), strings.TrimSpace(rest))
	if admin == "" {
		return ""
	}
	common := absFrom(admin, readLine(filepath.Join(admin, "commondir")))
	back := absFrom(admin, readLine(filepath.Join(admin, "gitdir")))
	if common == "" || back == "" {
		return ""
	}
	// The entry is <repo git dir>/worktrees/<id>, and it names this .git file back.
	if norm(filepath.Dir(admin)) != norm(filepath.Join(common, "worktrees")) || norm(back) != norm(gitFile) {
		return ""
	}
	return common
}

// readLine is the first line of a small regular file, trimmed, or "".
func readLine(p string) string {
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > gitFileMax {
		return ""
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(raw), "\n")
	return strings.TrimSpace(line)
}

// absFrom is p as git means it: absolute, or relative to dir. "" stays "".
func absFrom(dir, p string) string {
	if p == "" {
		return ""
	}
	p = filepath.FromSlash(p)
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	return filepath.Clean(p)
}
