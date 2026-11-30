package resolve

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tentaqles/tentaqles/internal/testutil"
)

// git runs git in dir with no user or system configuration.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com",
		"-c", "commit.gpgsign=false"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// A worktree that git itself adds outside every clients folder (where Orca and similar tools keep
// theirs) is the client its repository is in, and so is any subfolder of it. This runs the real
// git, so it holds for the files git writes today.
func TestResolve_GitWorktreeOutsideBases(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	cfg, root := fixture(t)
	repo := filepath.Join(root, "app")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "first")
	wt := filepath.Join(t.TempDir(), "feature")
	git(t, repo, "worktree", "add", "-q", wt, "-b", "feature")
	sub := filepath.Join(wt, "src", "deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{wt, sub} {
		r := Resolve(dir, cfg)
		if r.Workspace == nil || r.Workspace.Name != "acme" || r.Name != "acme" {
			t.Fatalf("%s: %+v, want client acme", dir, r)
		}
		if norm(r.Workspace.Root) != norm(root) {
			t.Fatalf("%s: root %s, want the client folder %s", dir, r.Workspace.Root, root)
		}
	}
}

// The same with the files written by hand, so it runs where git is not installed, and with the
// relative paths git writes when worktree.useRelativePaths is on.
func TestResolve_WorktreeOutsideBases(t *testing.T) {
	cfg, root := fixture(t)
	repo := filepath.Join(root, "app")
	wt := filepath.Join(t.TempDir(), "feature")
	admin := testutil.LinkedWorktree(t, repo, wt)
	if r := Resolve(wt, cfg); r.Workspace == nil || r.Workspace.Name != "acme" {
		t.Fatalf("absolute links: %+v, want client acme", r)
	}
	relAdmin, err := filepath.Rel(wt, admin)
	if err != nil {
		t.Skip("the two temp folders share no root: no relative path between them")
	}
	relBack, _ := filepath.Rel(admin, filepath.Join(wt, ".git"))
	write(t, filepath.Join(wt, ".git"), "gitdir: "+filepath.ToSlash(relAdmin)+"\n")
	write(t, filepath.Join(admin, "gitdir"), filepath.ToSlash(relBack)+"\n")
	if r := Resolve(wt, cfg); r.Workspace == nil || r.Workspace.Name != "acme" {
		t.Fatalf("relative links: %+v, want client acme", r)
	}
}

// A folder outside the clients folders gets a client only from a repository that lists it as a
// worktree. A .git file that merely points at a client's repository, at an entry that names
// another folder, or at an entry outside the repository's worktrees folder lends it nothing; nor
// does a worktree of a repository that is in no client folder, a repository of its own, or a
// folder under a clients folder that has no marker.
func TestResolve_WorktreeLendsNothingUnlisted(t *testing.T) {
	cfg, root := fixture(t)
	repo := filepath.Join(root, "app")
	listed := filepath.Join(t.TempDir(), "listed")
	admin := testutil.LinkedWorktree(t, repo, listed)
	neutral := func(name, dir, reason string) {
		t.Helper()
		if r := Resolve(dir, cfg); r.Workspace != nil || r.Unreadable || r.Reason != reason {
			t.Errorf("%s: %+v, want neutral (%s)", name, r, reason)
		}
	}

	pointsAtRepo := filepath.Join(t.TempDir(), "x")
	write(t, filepath.Join(pointsAtRepo, ".git"), "gitdir: "+filepath.ToSlash(filepath.Join(repo, ".git"))+"\n")
	neutral("a .git file naming the repository itself", pointsAtRepo, "outside any base")

	copied := filepath.Join(t.TempDir(), "copy")
	write(t, filepath.Join(copied, ".git"), "gitdir: "+filepath.ToSlash(admin)+"\n")
	neutral("a copy of a worktree's .git file", copied, "outside any base")

	// An entry the folder wrote for itself, outside the repository's worktrees folder, that
	// names the client's repository as its common dir.
	forged := filepath.Join(t.TempDir(), "forged")
	own := filepath.Join(forged, "entry")
	write(t, filepath.Join(forged, ".git"), "gitdir: "+filepath.ToSlash(own)+"\n")
	write(t, filepath.Join(own, "commondir"), filepath.ToSlash(filepath.Join(repo, ".git"))+"\n")
	write(t, filepath.Join(own, "gitdir"), filepath.ToSlash(filepath.Join(forged, ".git"))+"\n")
	neutral("an entry outside the repository", forged, "outside any base")

	// What a submodule, or a checkout made with --separate-git-dir, looks like: a .git file
	// naming a git directory inside the client's repository that is no worktree entry.
	module := filepath.Join(t.TempDir(), "module")
	moduleDir := filepath.Join(repo, ".git", "modules", "lib")
	write(t, filepath.Join(moduleDir, "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(module, ".git"), "gitdir: "+filepath.ToSlash(moduleDir)+"\n")
	neutral("a .git file naming a git directory that is no worktree entry", module, "outside any base")

	// A .git file too large to be one git wrote is not read.
	big := filepath.Join(t.TempDir(), "big")
	bigAdmin := testutil.LinkedWorktree(t, repo, big)
	write(t, filepath.Join(big, ".git"), "gitdir: "+filepath.ToSlash(bigAdmin)+"\n"+strings.Repeat("#", gitFileMax))
	neutral("an oversized .git file", big, "outside any base")

	elsewhere := filepath.Join(t.TempDir(), "wt")
	testutil.LinkedWorktree(t, filepath.Join(t.TempDir(), "repo"), elsewhere)
	neutral("a worktree of a repository in no client folder", elsewhere, "outside any base")

	ownRepo := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(filepath.Join(ownRepo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	neutral("a repository of its own", ownRepo, "outside any base")

	// A worktree of a repository in a folder with no marker is as neutral as that folder.
	plainWT := filepath.Join(t.TempDir(), "wt")
	testutil.LinkedWorktree(t, filepath.Join(filepath.Dir(root), "plain", "repo"), plainWT)
	neutral("a worktree of a repository in a folder with no marker", plainWT, "no marker")
}

// A worktree inside a clients folder is the client folder it sits in, whatever repository it
// belongs to: the folder decides first, as it always has.
func TestResolve_WorktreeUnderABaseIsItsFolder(t *testing.T) {
	cfg, root := fixture(t)
	base := filepath.Dir(root)
	inPlain := filepath.Join(base, "plain", "wt")
	testutil.LinkedWorktree(t, filepath.Join(root, "app"), inPlain)
	if r := Resolve(inPlain, cfg); r.Workspace != nil || r.Reason != "no marker" {
		t.Fatalf("a worktree of acme's repository under another folder: %+v, want neutral (no marker)", r)
	}
	inAcme := filepath.Join(root, ".claude", "worktrees", "topic")
	testutil.LinkedWorktree(t, filepath.Join(t.TempDir(), "repo"), inAcme)
	if r := Resolve(inAcme, cfg); r.Workspace == nil || r.Workspace.Name != "acme" {
		t.Fatalf("a folder under acme: %+v, want client acme", r)
	}
}
