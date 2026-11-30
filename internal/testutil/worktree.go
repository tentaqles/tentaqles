package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// LinkedWorktree writes the files `git worktree add <wt>` leaves, with no git process: repo gets
// a .git directory with an entry for the worktree under .git/worktrees/, and wt gets the .git
// file that names that entry. It returns the entry's folder.
func LinkedWorktree(t testing.TB, repo, wt string) string {
	t.Helper()
	admin := filepath.Join(repo, ".git", "worktrees", filepath.Base(wt))
	for p, body := range map[string]string{
		filepath.Join(wt, ".git"):           "gitdir: " + filepath.ToSlash(admin) + "\n",
		filepath.Join(admin, "commondir"):   "../..\n",
		filepath.Join(admin, "gitdir"):      filepath.ToSlash(filepath.Join(wt, ".git")) + "\n",
		filepath.Join(repo, ".git", "HEAD"): "ref: refs/heads/main\n",
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return admin
}
