package cmd

import (
	"testing"
)

// A command with no git in it decides without running git; a git command still reads the email
// and is still blocked on a mismatch.
func TestPreToolUse_GitLookupOnlyForGit(t *testing.T) {
	base := newBase(t)
	root := writeClient(t, base, "acme", "git: { email: dev@acme.test }\nidentities: { claude: {} }\n")
	t.Setenv("TQ_WS", "acme")
	calls := 0
	prevIn, prev := hookRunGitIn, hookRunGit
	t.Cleanup(func() { hookRunGitIn, hookRunGit = prevIn, prev })
	hookRunGitIn = func(dir string, args ...string) (string, error) { calls++; return "me@personal.test", nil }
	hookRunGit = func(args ...string) (string, error) { calls++; return "me@personal.test", nil }

	for _, cmdline := range []string{"ls -la", "cat notes.md | head -20", "Get-ChildItem"} {
		calls = 0
		in, _, err := gatherGuardInput(root, cmdline)
		if err != nil {
			t.Fatal(err)
		}
		if calls != 0 || in.ActualEmail != "" {
			t.Errorf("%q: ran git %d times (email %q); a command with no git must not", cmdline, calls, in.ActualEmail)
		}
	}
	for _, cmdline := range []string{"git commit -m x", "GIT push", "sh -c 'git push'"} {
		calls = 0
		in, _, err := gatherGuardInput(root, cmdline)
		if err != nil {
			t.Fatal(err)
		}
		if calls == 0 || in.ActualEmail != "me@personal.test" {
			t.Errorf("%q: ran git %d times (email %q); a git command must read the email", cmdline, calls, in.ActualEmail)
		}
	}
	in, _, _ := gatherGuardInput(root, "git commit -m x")
	if d := hookGuardDecide(in); !d.Block || d.Rule != "git-email-drift" {
		t.Errorf("git commit under the wrong email: got %+v, want a git-email-drift block", d)
	}
}
