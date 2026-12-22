package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tentaqles/tentaqles/internal/testutil"
)

// The deadlines are ordered under the shortest harness hook timeout (Claude
// Code 15 s in the plugin's hooks.json):
// decision deadline < process watchdog, then two seconds of room for tq's
// start before tq_hook.sh's TERM, whose KILL a second later stays under the
// harness timeout with a margin. A
// harness kills a slow hook and RUNS the call, so raising any of these past
// the harness timeout must fail here.
func TestHookDeadlinesUnderHarnessTimeouts(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "plugin", "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var hooks struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string  `json:"command"`
				Timeout float64 `json:"timeout"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &hooks); err != nil {
		t.Fatal(err)
	}
	claude := 0.0
	for _, g := range hooks.Hooks["PreToolUse"] {
		for _, h := range g.Hooks {
			if strings.Contains(h.Command, "tq_hook.sh") {
				claude = h.Timeout
			}
		}
	}
	if claude == 0 {
		t.Fatal("no tq_hook.sh PreToolUse timeout in hooks.json")
	}
	harness := time.Duration(claude) * time.Second
	sh, err := os.ReadFile(filepath.Join(root, "plugin", "scripts", "tq_hook.sh"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^_tq_deadline=(\d+)$`).FindSubmatch(sh)
	if m == nil {
		t.Fatal("no _tq_deadline in tq_hook.sh")
	}
	n, _ := strconv.Atoi(string(m[1]))
	term := time.Duration(n) * time.Second // the wrapper's TERM; its KILL follows a second later

	// tq's timers count from its own start, the wrapper's from launching it: startup is the room
	// a slow process start (Windows, an antivirus scan) has before the wrapper's TERM would land
	// ahead of tq's own deny and leave only a bare exit status.
	const startup = 2 * time.Second
	const margin = 5 * time.Second
	if hookDeadline >= hookWatchdog {
		t.Errorf("hookDeadline (%s) must be below hookWatchdog (%s)", hookDeadline, hookWatchdog)
	}
	if hookWatchdog+startup > term {
		t.Errorf("hookWatchdog (%s) + %s startup room must not pass tq_hook.sh's TERM at _tq_deadline (%s)", hookWatchdog, startup, term)
	}
	if kill := term + time.Second; kill > harness-margin {
		t.Errorf("tq_hook.sh's KILL (%s) must not pass the harness timeout (%s) minus %s", kill, harness, margin)
	}
}

// syncBuffer is a bytes.Buffer safe for the watchdog's goroutine.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test")
		}
		dir = parent
	}
}

// A pre-tool-use run that never reaches a decision is a deny with exit 2,
// an unknown flag, a stray argument.
func TestRunMainHookErrorsDeny(t *testing.T) {
	isolateHome(t)
	for _, args := range [][]string{
		{"claude-hook", "pre-tool-use", "--no-such-flag"},
		{"claude-hook", "pre-tool-use", "--agent", "codex"}, // an old Codex hook file
		{"claude-hook", "pre-tool-use", "--json=maybe"},
	} {
		var out, errOut bytes.Buffer
		code := RunMain(args, &out, &errOut)
		if code != 2 || !strings.Contains(errOut.String(), "BLOCKED [tq/guard-error]: tq could not run the hook") {
			t.Errorf("%v: code=%d err=%q", args, code, errOut.String())
		}
	}
	// Any other command keeps exit 1 for an error.
	var out, errOut bytes.Buffer
	if code := RunMain([]string{"doctor", "--no-such-flag"}, &out, &errOut); code != 1 {
		t.Errorf("doctor error: code %d", code)
	}
}

// The process watchdog answers a deny when the run is still going after
// hookWatchdog, whatever holds it (here a decision that never returns and a
// decision deadline set far out).
func TestRunMainWatchdogDenies(t *testing.T) {
	if k := os.Getenv(watchdogChildEnv); k != "" {
		watchdogChild(k)
		return
	}
	code, _, stderr := runWatchdogChild(t, "TestRunMainWatchdogDenies", "claude", hookPayloadFor(t, testutil.TempDir(t), "ls"))
	if code != 2 || !strings.Contains(stderr, "tq did not answer within") {
		t.Fatalf("code=%d err=%q", code, stderr)
	}
}
