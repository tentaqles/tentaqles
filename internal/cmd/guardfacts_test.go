package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tentaqles/tentaqles/internal/envplan"
	"github.com/tentaqles/tentaqles/internal/guard"
	"github.com/tentaqles/tentaqles/internal/manifest"
	"github.com/tentaqles/tentaqles/internal/paths"
	"github.com/tentaqles/tentaqles/internal/providers"
	"github.com/tentaqles/tentaqles/internal/testutil"
)

// hookRule runs the Claude Code hook on command in cwd and returns the rule that denied it, "" for
// an allow.
func hookRule(t *testing.T, cwd, command string) string {
	t.Helper()
	code, out, errOut := runHook(t, []string{"claude-hook", "pre-tool-use", "--json"}, hookPayloadFor(t, cwd, command))
	_, rest, _ := strings.Cut(out, `"rule":"`)
	rule, _, _ := strings.Cut(rest, `"`)
	if (code == 2) != (rule != "") {
		t.Fatalf("%q: code=%d rule=%q out=%s err=%s", command, code, rule, out, errOut)
	}
	return rule
}

func wantRules(t *testing.T, cwd string, want map[string]string) {
	t.Helper()
	for command, rule := range want {
		if got := hookRule(t, cwd, command); got != rule {
			t.Errorf("%q in %s: rule %q, want %q", command, filepath.Base(cwd), got, rule)
		}
	}
}

// What the client's terminal hides, the hook denies, in every spelling; what it keeps, the hook
// lets through.
func TestHook_DeniesWhatTheTerminalHides(t *testing.T) {
	root := setupTrustedWorkspaceWithManifest(t, "acme", "git: { provider: gitlab }\nidentities: { claude: {}, glab: {} }\nscope: [databricks]\n")
	t.Setenv("GLAB_CONFIG_DIR", paths.IdentityDir("acme", "glab"))
	ws, err := findWorkspace("acme")
	if err != nil {
		t.Fatal(err)
	}
	hidden := envplan.LayerFor(ws).Masked()
	if len(hidden) < 40 {
		t.Fatalf("the terminal hides only %v", hidden)
	}
	in, _, err := gatherGuardInput(root, "vercel deploy") // the facts are the same for every CLI
	if err != nil {
		t.Fatal(err)
	}
	for _, exe := range hidden {
		for _, command := range []string{exe + " deploy", "X=1 " + exe + ".exe deploy"} {
			in.Command = command
			if d := guard.Decide(in); d.Rule != "out-of-scope" {
				t.Errorf("%q: rule %q, want out-of-scope", command, d.Rule)
			}
		}
	}
	wantRules(t, root, map[string]string{
		"vercel deploy":             "out-of-scope",
		"glab mr create":            "", // its git host
		"databricks jobs run-now 1": "", // in its scope
		"claude --resume":           "", // every client has it
		"docker push x":             "", // generic: talks to what the project configures
		"terraform apply":           "",
		"snow sql":                  "", // a name other programs use
		"gh --version && snow sql":  "",
		"vercel --version":          "",
	})
}

// A manifest that names no git host may be on GitHub: gh is not out of its scope.
func TestHook_NoGitHostKeepsGH(t *testing.T) {
	root := setupTrustedWorkspaceWithManifest(t, "acme", "git: { email: dev@acme.example }\n")
	wantRules(t, root, map[string]string{"gh pr list": "", "glab mr list": "out-of-scope"})
}

// Outside every client folder an account's CLI has no identity to run with. An agent, a generic
// tool and local work pass.
func TestHook_NeutralFolderKnowsTheCatalog(t *testing.T) {
	isolateHome(t)
	dir := testutil.TempDir(t)
	wantRules(t, dir, map[string]string{
		"glab mr create":         "neutral-remote",
		"vercel deploy":          "neutral-remote",
		"time databricks jobs":   "neutral-remote",
		"claude -p hi":           "",
		"terraform plan":         "",
		"supabase --help":        "",
		"git commit -m 'glab x'": "",
	})
}

// The messages name the right client and what to do.
func TestHook_MessagesNameTheClient(t *testing.T) {
	base := newBase(t)
	acme := writeClient(t, base, "acme", "git: { provider: github }\n")
	writeClient(t, base, "globex", "git: { provider: github }\n")
	for command, want := range map[string]string{
		"vercel deploy":            "'vercel' is a CLI of Vercel, which client acme does not use.",
		"cd ../globex && git push": "'git' would run in a folder of client globex with the identity of acme.",
	} {
		if _, _, errOut := runHook(t, []string{"claude-hook", "pre-tool-use"}, hookPayloadFor(t, acme, command)); !strings.Contains(errOut, want) {
			t.Errorf("%q: %s", command, errOut)
		}
	}
}

// A provider's variable that the client leaves empty is no drift: Windows cannot hold an empty one.
func TestLoginDrift_EmptyAndAmbiguous(t *testing.T) {
	setupTrustedWorkspaceWithManifest(t, "acme", "identities: { snowflake: {}, gh: {} }\n")
	ws, err := findWorkspace("acme")
	if err != nil {
		t.Fatal(err)
	}
	got := loginDrift(ws, func(string) (string, bool) { return "", false })
	if got["snow"] != "" || got["snowsql"] == "" || got["gh"] == "" {
		t.Fatalf("snow is a name other programs use, snowsql and gh are not: %v", got)
	}
}

// Reading many folders resolves none of them.
func TestHook_ReadsResolveNoFolder(t *testing.T) {
	command := strings.Repeat("git -C ../x status; ls ../y; cd ../z; ", 50)
	if dirs := guard.Dirs(command, map[string]string{"vercel": "Vercel"}); len(dirs) != 0 {
		t.Fatalf("%d folders to resolve", len(dirs))
	}
	if dirs := guard.Dirs("cd ../x && vercel deploy; git -C ../y push", map[string]string{"vercel": "Vercel"}); len(dirs) != 2 {
		t.Fatalf("dirs=%v", dirs)
	}
}

// A CLI is judged by the login this shell gives it, not by the one the client has on disk.
func TestHook_LoginDrift(t *testing.T) {
	root := setupTrustedWorkspaceWithManifest(t, "acme",
		"git: { provider: github }\ncloud: { provider: azure }\nidentities: { claude: {}, gh: {}, az: {}, npm: {} }\n")
	home := paths.IdentityDir("acme", "gh")
	unsetenv(t, "AZURE_CONFIG_DIR")
	unsetenv(t, "GH_CONFIG_DIR")
	wantRules(t, root, map[string]string{
		"gh pr create":                     "login-drift",
		"az vm create":                     "login-drift",
		"npm test":                         "", // generic: its registry belongs to the project
		"gh --version":                     "",
		"tentaqles run acme -- gh pr list": "", // the fix the message gives
	})
	t.Setenv("GH_CONFIG_DIR", filepath.ToSlash(home))
	wantRules(t, root, map[string]string{"gh pr create": "", "az vm create": "login-drift"})
	t.Setenv("GH_CONFIG_DIR", filepath.Join(filepath.Dir(home), "other"))
	_, _, errOut := runHook(t, []string{"claude-hook", "pre-tool-use"}, hookPayloadFor(t, root, "gh pr create"))
	if !strings.Contains(errOut, "[identity/login-drift]") || !strings.Contains(errOut, "GH_CONFIG_DIR is ") || !strings.Contains(errOut, "tentaqles run acme -- gh") {
		t.Fatalf("err=%q", errOut)
	}
}

// In the client's own terminal no CLI of the catalog drifts: a provider whose variable the terminal
// does not set would be denied for good.
func TestHook_NoLoginDriftInTheClientsTerminal(t *testing.T) {
	var body strings.Builder
	body.WriteString("git: { provider: github }\nidentities:\n")
	n := 0
	for _, p := range providers.MustLoad().All() {
		if p.CLI != nil && len(p.Identity.Env) > 0 {
			body.WriteString("  " + p.ID + ": {}\n")
			n++
		}
	}
	setupTrustedWorkspaceWithManifest(t, "acme", body.String())
	ws, err := findWorkspace("acme")
	if err != nil {
		t.Fatal(err)
	}
	desired := envplan.Desired(ws)
	inTerminal := func(k string) (string, bool) { v, ok := desired[k]; return v, ok }
	if got := loginDrift(ws, inTerminal); n < 20 || len(got) != 0 {
		t.Fatalf("%d providers, drift in the client's own terminal: %v", n, got)
	}
	if got := loginDrift(ws, func(string) (string, bool) { return "", false }); len(got) < 10 {
		t.Fatalf("no variable set: only %v drift", got)
	}
}

// The gh user is asked for in the environment the command inherits: a GH_TOKEN left in the shell, which
// gh prefers to the client's login, is the user the command would run as.
func TestHook_GHUserIsTheOneTheCommandRunsAs(t *testing.T) {
	root := setupTrustedWorkspaceWithManifest(t, "acme", "git: { provider: github, user: acme-dev }\nidentities: { claude: {}, gh: {} }\n")
	bin, log := testutil.TempDir(t), filepath.Join(testutil.TempDir(t), "env.log")
	gh := testutil.NewFakeProgram(t, bin, "gh", testutil.FakeSpec{Stdout: "personal-user\n", EnvLog: log, EnvNames: []string{"GH_TOKEN", "GH_CONFIG_DIR"}})
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	home := paths.IdentityDir("acme", "gh")
	t.Setenv("GH_CONFIG_DIR", home)
	t.Setenv("GH_TOKEN", "not-a-real-token")
	wantRules(t, root, map[string]string{"gh pr create": "gh-user"})
	seen := testutil.ReadFakeEnv(t, log)
	if len(seen) != 1 || seen[0]["GH_TOKEN"] != "not-a-real-token" || seen[0]["GH_CONFIG_DIR"] != home {
		t.Fatalf("gh was asked with %d calls, or not with the command's environment", len(seen))
	}
	testutil.WriteFakeSpec(t, gh, testutil.FakeSpec{Stdout: "acme-dev\n"})
	wantRules(t, root, map[string]string{"gh pr create": "", "X=1 gh.exe pr create": ""})
}

// A command that steps into another client's folder still carries this session's identity.
func TestHook_OtherClientsFolder(t *testing.T) {
	base := newBase(t)
	acme := writeClient(t, base, "acme", "git: { email: dev@acme.example }\n")
	globex := writeClient(t, base, "globex", "git: { email: dev@globex.example }\n")
	broken := writeClient(t, base, "broken", "nonsense: [\n")
	t.Setenv("TQ_WS", "acme")
	prevIn, prev := hookRunGitIn, hookRunGit
	t.Cleanup(func() { hookRunGitIn, hookRunGit = prevIn, prev })
	hookRunGitIn = func(string, ...string) (string, error) { return "dev@acme.example", nil }
	hookRunGit = func(...string) (string, error) { return "dev@acme.example", nil }
	sub := filepath.Join(acme, "api", "src")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(globex, manifest.FileName)); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"cd ../globex && git push":                                    "other-client",
		"git -C '" + globex + "' commit -m x":                         "other-client",
		"cd '" + filepath.ToSlash(globex) + "/api/new' && gh pr list": "other-client",
		"cd '" + broken + "' && git push":                             "other-client",
		"cd ../globex && git log":                                     "",
		"cd api && git push":                                          "",
		"cd /nowhere && git push":                                     "",
	}
	if runtime.GOOS == "windows" {
		p := filepath.ToSlash(globex)
		want["cd '/"+strings.ToLower(p[:1])+p[2:]+"' && git push"] = "other-client" // as Git Bash writes it
	}
	wantRules(t, acme, want)
	wantRules(t, sub, map[string]string{"cd ../../../globex && git push": "other-client", "cd ../.. && git push": ""})
}

// The Codex hook applies the same rules.
func TestCodexPreToolUse_OutOfScopeDenies(t *testing.T) {
	root := setupTrustedWorkspaceWithManifest(t, "acme", "git: { provider: github }\n")
	code, out, _ := runHook(t, []string{"codex-hook", "pre-tool-use"}, hookPayloadFor(t, root, "vercel deploy"))
	if code != 0 || !strings.Contains(out, `"permissionDecision":"deny"`) || !strings.Contains(out, "identity/out-of-scope") {
		t.Fatalf("code=%d out=%s", code, out)
	}
}
