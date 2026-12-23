package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fixture struct {
	Cases []struct {
		Name           string   `json:"name"`
		Command        string   `json:"command"`
		Client         string   `json:"client"`
		Neutral        bool     `json:"neutral"`
		NeutralReason  string   `json:"neutral_reason"`
		Blocked        []string `json:"blocked"`
		CloudProvider  string   `json:"cloud_provider"`
		ExpectedEmail  string   `json:"expected_email"`
		ActualEmail    string   `json:"actual_email"`
		ExpectedGHUser string   `json:"expected_gh_user"`
		ActualGHUser   string   `json:"actual_gh_user"`
		Findings       []string `json:"findings"`

		OutOfScope map[string]string `json:"out_of_scope"`
		CLIs       map[string]string `json:"clis"`
		LoginDrift map[string]string `json:"login_drift"`
		DirClients map[string]string `json:"dir_clients"`

		Expect struct {
			TQ struct {
				Block bool   `json:"block"`
				Rule  string `json:"rule"`
			} `json:"tq"`
		} `json:"expect"`
	} `json:"cases"`
}

func TestCanonicalSuite(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "guard_cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) != 217 {
		t.Fatalf("canonical suite must have 217 cases, got %d", len(f.Cases))
	}
	for _, c := range f.Cases {
		t.Run(c.Name, func(t *testing.T) {
			d := Decide(Input{
				Command: c.Command, Client: c.Client, Neutral: c.Neutral, NeutralReason: c.NeutralReason,
				Blocked: c.Blocked, CloudProvider: c.CloudProvider,
				ExpectedEmail: c.ExpectedEmail, ActualEmail: c.ActualEmail,
				ExpectedGHUser: c.ExpectedGHUser, ActualGHUser: c.ActualGHUser, Findings: c.Findings,
				OutOfScope: c.OutOfScope, CLIs: c.CLIs, LoginDrift: c.LoginDrift, DirClients: c.DirClients,
			})
			if d.Block != c.Expect.TQ.Block {
				t.Fatalf("block=%v want %v (reason %q)", d.Block, c.Expect.TQ.Block, d.Reason)
			}
			if c.Expect.TQ.Block && d.Rule != c.Expect.TQ.Rule {
				t.Fatalf("rule=%q want %q", d.Rule, c.Expect.TQ.Rule)
			}
			if d.Block && !strings.HasPrefix(d.Reason, "BLOCKED [identity/"+d.Rule+"]: ") {
				t.Fatalf("reason must start with BLOCKED [identity/<rule>]: got %q", d.Reason)
			}
		})
	}
}

func TestStartsWith(t *testing.T) {
	cases := []struct {
		cmd, prefix string
		want        bool
	}{
		{"git push", "git", true},
		{"github", "git", false},
		{"echo x; gh pr list", "gh", true},
		{"echo x || az login", "az", true},
		{"  aws s3 ls", "aws", true},
		{"gh", "gh", true},
		{"git push --force", "git push --force", true},
		{"git push --force-with-lease", "git push --force", false},
		// Separators must also catch newlines and
		// common command-substitution/grouping wrappers.
		{"echo x\ngit push", "git", true},
		{"$(gh api user)", "gh", true},
	}
	for _, c := range cases {
		if got := StartsWith(c.cmd, c.prefix); got != c.want {
			t.Errorf("StartsWith(%q,%q)=%v want %v", c.cmd, c.prefix, got, c.want)
		}
	}
}

func TestReadOnlyGit(t *testing.T) {
	for _, c := range []string{"git status", "git --no-pager log -3", "git -C x diff", "git remote -v", "git branch -a", "git status; git log"} {
		if !IsReadOnlyGit(c) {
			t.Errorf("%q should be read-only", c)
		}
	}
	for _, c := range []string{"git commit -m x", "git push", "git branch -D x", "git remote add o u", "ls", "git status && git commit -m x"} {
		if IsReadOnlyGit(c) {
			t.Errorf("%q should NOT be read-only", c)
		}
	}
}

func TestRemoteMutationChainedAndWrapped(t *testing.T) {
	for _, c := range []string{"git status && git push origin main", "(git push)"} {
		if !IsRemoteMutation(c) {
			t.Errorf("%q should be a remote mutation", c)
		}
	}
}

// The single `&` (background) is a separator too.
func TestSingleAmpersandIsSeparator(t *testing.T) {
	for _, c := range []struct {
		cmd, prefix string
		want        bool
	}{
		{"sleep 0 & git push", "git", true},
		{"sleep 0 & gh pr list", "gh", true},
		{"sleep 0 && git push", "git", true},
		{"echo a&b", "b", true},
		{"echo grand", "and", false},
	} {
		if got := StartsWith(c.cmd, c.prefix); got != c.want {
			t.Errorf("StartsWith(%q,%q)=%v want %v", c.cmd, c.prefix, got, c.want)
		}
	}
	if !IsRemoteMutation("sleep 0 & git push") {
		t.Error("`sleep 0 & git push` must be a remote mutation")
	}
	if !IsRemoteMutation("sleep 0 & gh api user") {
		t.Error("`sleep 0 & gh api user` must be a remote mutation")
	}
	if IsReadOnlyGit("git status & git push") {
		t.Error("`git status & git push` must not be read-only")
	}
}

// Inline identity overrides are blocked outright.
func TestInlineIdentityOverride(t *testing.T) {
	for _, c := range []string{
		"git -c user.email=x@y.z commit -m x",
		"git -c user.name=Someone commit -m x",
		"git --config-env=user.email=EMAIL commit -m x",
		"git --config-env=user.name=NAME commit -m x",
		"git -c User.Email=x@y.z commit -m x",
		"echo hi && git -c user.email=x@y.z push",
		"git -c user.email=x@y.z status",
	} {
		if !HasInlineIdentityOverride(c) {
			t.Errorf("%q should be an inline identity override", c)
		}
		d := Decide(Input{Command: c, Client: "acme", ExpectedEmail: "dev@acme.com"})
		if !d.Block || d.Rule != "git-email-drift" {
			t.Errorf("Decide(%q) = %+v, want block git-email-drift", c, d)
		}
	}
	for _, c := range []string{
		"git -c core.pager=cat log",
		"git -C repo commit -m x",
		"git commit -m 'user.email=x'",
		"gh -c user.email=x api user",
	} {
		if HasInlineIdentityOverride(c) {
			t.Errorf("%q should NOT be an inline identity override", c)
		}
	}
	// Blocks regardless of ActualEmail, and only when the workspace pins one.
	if d := Decide(Input{Command: "git -c user.email=x@y.z commit", Client: "acme", ExpectedEmail: "dev@acme.com", ActualEmail: "dev@acme.com"}); !d.Block {
		t.Error("inline override must block even when the configured email matches")
	}
	if d := Decide(Input{Command: "git -c user.email=x@y.z commit", Client: "acme"}); d.Block {
		t.Error("no expected email: nothing to protect, must not block")
	}
	// It is not a remote mutation, so the fallback guard leaves it alone.
	if IsRemoteMutation("git -c user.email=x@y.z commit -m x") {
		t.Error("`git -c user.email=... commit` is not a remote mutation")
	}
}

// Read-only git is exempt from env-drift; mutating git is not.
func TestReadOnlyGitExemptFromEnvDrift(t *testing.T) {
	for _, finding := range []string{"env-drift"} {
		if d := Decide(Input{Command: "git status", Client: "acme", Findings: []string{finding}}); d.Block {
			t.Errorf("%s: `git status` must be allowed, got %+v", finding, d)
		}
		if d := Decide(Input{Command: "git commit -m x", Client: "acme", Findings: []string{finding}}); !d.Block || d.Rule != finding {
			t.Errorf("%s: `git commit` must block with that rule, got %+v", finding, d)
		}
		if d := Decide(Input{Command: "git status && git commit -m x", Client: "acme", Findings: []string{finding}}); !d.Block || d.Rule != finding {
			t.Errorf("%s: chained mutating git must block, got %+v", finding, d)
		}
	}
}

// cloud.also lets a workspace use a second cloud CLI; every other cloud CLI
// stays blocked, and the primary provider keeps working.
func TestExtraClouds(t *testing.T) {
	base := Input{Client: "acme", CloudProvider: "azure", ExtraClouds: []string{"AWS"}}
	cases := []struct {
		cmd   string
		block bool
	}{
		{"az account show", false},
		{"aws sts get-caller-identity", false},
		{"gcloud projects list", true},
		{"doctl account get", true},
	}
	for _, c := range cases {
		in := base
		in.Command = c.cmd
		d := Decide(in)
		if d.Block != c.block {
			t.Fatalf("%q: block=%v want %v (%s)", c.cmd, d.Block, c.block, d.Reason)
		}
		if c.block && d.Rule != "wrong-cloud" {
			t.Fatalf("%q: rule=%q want wrong-cloud", c.cmd, d.Rule)
		}
	}
	// Without cloud.also the second cloud is still refused.
	in := Input{Client: "acme", CloudProvider: "azure", Command: "aws s3 ls"}
	if d := Decide(in); !d.Block || d.Rule != "wrong-cloud" {
		t.Fatalf("aws without cloud.also: block=%v rule=%q", d.Block, d.Rule)
	}
}

// Outside every client folder a remote or cloud command is refused, and the reason says how to
// get an identity; a local command passes.
func TestNeutralRemoteNamesReach(t *testing.T) {
	d := Decide(Input{Command: "git push", Neutral: true, NeutralReason: "outside any base"})
	if !d.Block || d.Rule != "neutral-remote" || !strings.Contains(d.Reason, "tentaqles reach") || strings.Contains(d.Reason, "tq allow") {
		t.Fatalf("%+v", d)
	}
	if d := Decide(Input{Command: "ls -la", Neutral: true, NeutralReason: "outside any base"}); d.Block {
		t.Fatalf("a local command outside a client was refused: %+v", d)
	}
}
