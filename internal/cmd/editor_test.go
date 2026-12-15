package cmd

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tentaqles/tentaqles/internal/manifest"
	"github.com/tentaqles/tentaqles/internal/paths"
	"github.com/tentaqles/tentaqles/internal/testutil"
)

// editorArgs are arguments the VS Code extension starts a session with.
var editorArgs = []string{"--output-format", "stream-json", "--input-format", "stream-json",
	"--permission-prompt-tool=stdio", "--allow-dangerously-skip-permissions"}

// fakeEditorExec replaces execEditor for the test and returns the recorded calls.
func fakeEditorExec(t *testing.T) *[]launched {
	t.Helper()
	var calls []launched
	prev := execEditor
	execEditor = func(name string, args, env []string) error {
		m := map[string]string{}
		for _, kv := range env {
			k, v, _ := strings.Cut(kv, "=")
			m[strings.ToUpper(k)] = v
		}
		calls = append(calls, launched{name, append([]string(nil), args...), m})
		return nil
	}
	t.Cleanup(func() { execEditor = prev })
	return &calls
}

// bundledClaude is the path of the claude an editor ships, as the extension names it.
func bundledClaude(t *testing.T) string {
	t.Helper()
	return filepath.Join(testutil.TempDir(t), "native-binary", testutil.FakeFile("claude"))
}

// runAsEditor runs tentaqles the way the extension does and returns its exit code and stderr.
func runAsEditor(t *testing.T, claude string, args ...string) (int, string) {
	t.Helper()
	var out, errw bytes.Buffer
	code := RunMain(append([]string{claude}, args...), &out, &errw)
	if out.Len() != 0 {
		t.Errorf("stdout is the session's stream; tentaqles wrote %q", out.String())
	}
	return code, errw.String()
}

// The open folder chooses the client, whatever the editor passes: another client's config home and
// name in its environment (a VS Code profile's settings) reach no session.
func TestEditor_TheFolderChoosesTheClient(t *testing.T) {
	roots := mkWorkspacesInOneBase(t, "acme", "globex")
	calls := fakeEditorExec(t)
	claude := bundledClaude(t)
	t.Setenv("CLAUDE_CONFIG_DIR", paths.IdentityDir("globex", "claude"))
	t.Setenv("TQ_WS", "globex")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "claude-vscode")
	sub := filepath.Join(roots["acme"], "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	chdir(t, sub)
	if code, errs := runAsEditor(t, claude, editorArgs...); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if len(*calls) != 1 {
		t.Fatalf("calls %+v", *calls)
	}
	c := (*calls)[0]
	if c.name != claude {
		t.Errorf("ran %q; want the editor's own claude %q", c.name, claude)
	}
	if got := strings.Join(c.args, " "); got != strings.Join(editorArgs, " ") {
		t.Errorf("args %q; want the editor's, with no permission flag added", got)
	}
	if c.env["TQ_WS"] != "acme" || !samePathT(c.env["CLAUDE_CONFIG_DIR"], paths.IdentityDir("acme", "claude")) {
		t.Errorf("identity env: TQ_WS=%q CLAUDE_CONFIG_DIR=%q", c.env["TQ_WS"], c.env["CLAUDE_CONFIG_DIR"])
	}
	if c.env["CLAUDE_CODE_ENTRYPOINT"] != "claude-vscode" {
		t.Errorf("the editor's own variables must reach claude")
	}
}

// A neutral folder is no client's, as with `tentaqles run .`.
func TestEditor_NeutralFolderCarriesNoClient(t *testing.T) {
	mkLaunchWS(t, "acme")
	calls := fakeEditorExec(t)
	t.Setenv("CLAUDE_CONFIG_DIR", paths.IdentityDir("acme", "claude"))
	t.Setenv("TQ_WS", "acme")
	chdir(t, testutil.TempDir(t))
	if code, errs := runAsEditor(t, bundledClaude(t), editorArgs...); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	c := (*calls)[0]
	if c.env["TQ_WS"] != "" || c.env["CLAUDE_CONFIG_DIR"] != "" {
		t.Fatalf("a client reached a neutral folder: TQ_WS=%q CLAUDE_CONFIG_DIR=%q", c.env["TQ_WS"], c.env["CLAUDE_CONFIG_DIR"])
	}
}

// A session needs the guard, as in a terminal; signing in and out does not.
func TestEditor_RefusesWithNoGuardHook(t *testing.T) {
	root, _ := mkGuardWS(t, "acme", guardOpts{Absent: true})
	calls := fakeEditorExec(t)
	claude := bundledClaude(t)
	chdir(t, root)
	code, errs := runAsEditor(t, claude, editorArgs...)
	if code == 0 || !strings.Contains(errs, "without the tentaqles guard") || !strings.Contains(errs, guardFix) || len(*calls) != 0 {
		t.Fatalf("want the refusal with its fix, got exit %d %q (calls %+v)", code, errs, *calls)
	}
	if code, errs := runAsEditor(t, claude, "auth", "status", "--json"); code != 0 || len(*calls) != 1 {
		t.Fatalf("auth status: exit %d %q", code, errs)
	}
}

// Where the folder can't say which client it is, nothing runs: claude would use the developer's own
// login.
func TestEditor_RefusesWhenTheClientIsUnknown(t *testing.T) {
	base := newBase(t)
	calls := fakeEditorExec(t)
	claude := bundledClaude(t)

	broken := filepath.Join(base, "acme")
	writeTB(t, filepath.Join(broken, manifest.FileName), string(manifest.MarkerBytes("acme"))) // no manifest
	chdir(t, broken)
	if code, errs := runAsEditor(t, claude, editorArgs...); code == 0 || !strings.Contains(errs, "tentaqles doctor") {
		t.Errorf("a client folder without its manifest: exit %d %q", code, errs)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	chdir(t, home)
	for _, args := range [][]string{{"auth", "login", "--gateway-json"}, {"auth", "logout"}, {"--safe-mode", "auth", "logout", "--json"}} {
		if code, errs := runAsEditor(t, claude, args...); code == 0 || !strings.Contains(errs, "tentaqles login") {
			t.Errorf("%v from the home folder: exit %d %q", args, code, errs)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("nothing may run: %+v", *calls)
	}
	if code, errs := runAsEditor(t, claude, "auth", "status", "--json"); code != 0 {
		t.Errorf("auth status changes no login: exit %d %q", code, errs)
	}
}

func TestEditorLaunch(t *testing.T) {
	abs := testutil.TempDir(t)
	for _, c := range []struct {
		args []string
		want bool
	}{
		{[]string{filepath.Join(abs, "claude")}, true},
		{[]string{filepath.Join(abs, testutil.FakeFile("claude")), "-p", "hi"}, true},
		{[]string{filepath.Join(abs, "aws")}, false}, // not a way to run any program
		{[]string{"claude"}, false},
		{[]string{"run", ".", "--", filepath.Join(abs, "claude")}, false},
		{[]string{"claude-hook", "pre-tool-use"}, false},
		{nil, false},
	} {
		if got := editorLaunch(c.args); got != c.want {
			t.Errorf("editorLaunch(%q) = %v; want %v", c.args, got, c.want)
		}
	}
}

// asTq is tentaqles (this test binary) as a real process in dir.
func asTq(dir string, args ...string) *exec.Cmd {
	self, _ := os.Executable()
	c := exec.Command(self, args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "TQ_TEST_BE_TQ=1")
	return c
}

// The editor sees claude itself: its output and its exit code.
func TestEditor_OutputAndExitCodePassThrough(t *testing.T) {
	root := mkLaunchWS(t, "acme")
	claude := testutil.NewFakeProgram(t, testutil.TempDir(t), "claude", testutil.FakeSpec{Stdout: "{\"type\":\"x\"}\n", Stderr: "note", Exit: 7})
	c := asTq(root, append([]string{claude}, editorArgs...)...)
	var out, errw bytes.Buffer
	c.Stdout, c.Stderr = &out, &errw
	_ = c.Run()
	if c.ProcessState.ExitCode() != 7 || out.String() != "{\"type\":\"x\"}\n" || errw.String() != "note" {
		t.Fatalf("exit %d, stdout %q, stderr %q", c.ProcessState.ExitCode(), out.String(), errw.String())
	}
}

// The editor stops a session by killing the program it started: claude must not outlive it. The
// session holds the output pipe, so the pipe ends when the session has.
func TestEditor_KillingItEndsClaude(t *testing.T) {
	root := mkLaunchWS(t, "acme")
	pids := filepath.Join(testutil.TempDir(t), "pids")
	claude := testutil.NewFakeProgram(t, testutil.TempDir(t), "claude", testutil.FakeSpec{PidFile: pids, SleepMS: 60_000})
	c := asTq(root, append([]string{claude}, editorArgs...)...)
	out, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	for i := 0; ; i++ {
		if raw, _ := os.ReadFile(pids); len(raw) > 0 {
			break
		}
		if i == 400 {
			_ = c.Process.Kill()
			t.Fatal("claude did not start")
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err := c.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, out); close(ended) }()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Error("claude still runs after the editor killed the program it started")
		for _, pid := range testutil.ReadPids(t, pids) {
			if p, err := os.FindProcess(pid); err == nil {
				_ = p.Kill()
			}
		}
	}
	_ = c.Wait()
}
