package guard

import "testing"

func TestIsReadOnlyGit(t *testing.T) {
	for _, c := range []string{
		"status", "log -3", "diff", "show HEAD", "rev-parse HEAD", "ls-files", "blame a.go", "describe --tags", "shortlog -s",
		"grep x", "rev-list HEAD", "merge-base a b", "for-each-ref", "show-ref", "name-rev HEAD", "cat-file -p HEAD",
		"ls-tree HEAD", "check-ignore a", "count-objects", "help push", "version", "diff-tree HEAD", "diff-index HEAD",
		"diff-files", "cherry", "range-diff a b", "show-branch", "whatchanged", "check-attr -a x",
		"branch", "branch -a", "branch -vv", "branch --show-current", "branch --contains abc", "branch -l 'a*' 'b*'", "branch --merged main -r",
		"remote", "remote -v", "remote show origin", "remote get-url origin",
		"tag", "tag -l 'v*'", "tag --list", "tag -n", "tag -n5", "tag --contains abc", "tag --points-at HEAD", "tag --sort=-v:refname",
		"tag --sort -creatordate", "tag --format '%(refname)'", "tag --merged main", "tag --no-merged main", "tag --no-contains abc",
		"config user.email", "config --get user.email", "config --get-all a.b", "config --get-regexp a", "config --get-urlmatch a b",
		"config -l", "config --list --show-origin", "config --global user.email", "config -f x a.b", "config --type bool a.b",
		"config get user.email", "config get --all user.email", "config list --local", "config --null --name-only --list",
		"stash list", "stash show -p", "worktree list", "reflog", "reflog show main", "reflog main", "reflog -5",
		"submodule status", "notes list", "notes show HEAD", "symbolic-ref HEAD", "symbolic-ref --short HEAD",
	} {
		if !IsReadOnlyGit("git " + c) {
			t.Errorf("git %s reads, and is judged a write", c)
		}
	}
	for _, c := range []string{
		"commit -m x", "add .", "push", "fetch", "ls-remote", "archive HEAD", "bisect log",
		"branch a b", "branch -d a", "branch -Dq a", "branch --list a -D b", "branch --edit-description", "branch --set-upstream-to=o/x", "branch -u o/x",
		"remote add a b", "remote update", "tag v1", "tag -d v1", "tag -a v1 -m x", "tag -n-1 v9", "tag --unknown",
		"config a.b c", "config --add a.b c", "config --unset a.b", "config set a.b c", "config unset a.b", "config edit", "config a.b c --get", "config a.b --global",
		"stash", "stash pop", "stash drop", "worktree add x", "worktree", "reflog expire --all", "reflog delete x",
		"submodule", "submodule update", "notes add", "symbolic-ref HEAD refs/heads/x", "symbolic-ref -d HEAD",
	} {
		if IsReadOnlyGit("git " + c) {
			t.Errorf("git %s writes, and is judged a read", c)
		}
	}
}
