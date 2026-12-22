package integration

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The knowledge base (AGENTS.md, knowledge/, playbooks/) is a map of this repository that people and
// agents act on, so a wrong line in it is a bug. These tests hold it to the code: what it cites
// exists, every package is on the map, every guarantee names tests that exist, and what an agent
// loads stays small. knowledge/_meta/schema.md states the rules they check.

var updateKnowledge = flag.Bool("update-knowledge", false, "rewrite the generated knowledge/*/_index.md files")

var repoRoot = filepath.Join("..", "..")

// The shelves whose _index.md is generated, and the note type each holds.
var shelves = map[string]string{"objects": "object", "processes": "process", "guarantees": "guarantee", "product": "product"}

// The sections a note of each type must have.
var noteSections = map[string][]string{
	"object":    {"Why this shape", "Shape", "Connected to", "If you change this", "See"},
	"process":   {"Input, movement, output", "Steps", "If you change this", "See"},
	"guarantee": {"Tests", "See"},
	"product":   {},
}

const (
	entryMaxLines  = 60
	walkMaxTokens  = 8000 // entry file + hub + one note, or entry file + one playbook + its inputs
	bytesPerToken  = 4    // a rough English estimate; the limit has slack for it
	citationPrefix = `(?:internal|cmd|plugin|test|docs|installers|knowledge|playbooks|\.github|\.claude-plugin)/`
)

var (
	// `internal/guard/guard.go#Decide`: a file, and a symbol declared in it (Go) or a text it holds.
	citation = regexp.MustCompile("`(" + citationPrefix + "[^`\\s#*<>{}]*)(?:#([^`]+))?`")
	testName = regexp.MustCompile("`(Test[A-Za-z0-9_]+|test_[a-z0-9_]+)(\\*?)`")
)

type note struct {
	rel, body string
	front     struct {
		Type, Description, Status, Verified string
	}
}

func readRepo(t *testing.T, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

func markdownUnder(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "_templates" {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".md") {
			rel, err := filepath.Rel(repoRoot, p)
			if err != nil {
				return err
			}
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func knowledgeFiles(t *testing.T) []string {
	t.Helper()
	return append(append([]string{"AGENTS.md"}, markdownUnder(t, "knowledge")...), markdownUnder(t, "playbooks")...)
}

func shelfNotes(t *testing.T, shelf string) []note {
	t.Helper()
	var out []note
	for _, rel := range markdownUnder(t, "knowledge/"+shelf) {
		if base := path.Base(rel); base == "_index.md" || base == "CONTEXT.md" {
			continue
		}
		n := note{rel: rel}
		front, body, ok := strings.Cut(strings.TrimPrefix(readRepo(t, rel), "---\n"), "\n---\n")
		if !ok {
			t.Errorf("%s has no frontmatter", rel)
			continue
		}
		if err := yaml.Unmarshal([]byte(front), &n.front); err != nil {
			t.Errorf("%s: %v", rel, err)
		}
		n.body = body
		out = append(out, n)
	}
	if len(out) == 0 {
		t.Fatalf("knowledge/%s holds no notes", shelf)
	}
	return out
}

func noteTitle(body string) string {
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, "# ") {
			return strings.TrimPrefix(l, "# ")
		}
	}
	return ""
}

// goSymbols are the names a Go file declares at the top level; a method is also Type.Method.
func goSymbols(t *testing.T, file string) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			out[d.Name.Name] = true
			if d.Recv != nil && len(d.Recv.List) == 1 {
				typ := d.Recv.List[0].Type
				if s, ok := typ.(*ast.StarExpr); ok {
					typ = s.X
				}
				if id, ok := typ.(*ast.Ident); ok {
					out[id.Name+"."+d.Name.Name] = true
				}
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					out[s.Name.Name] = true
				case *ast.ValueSpec:
					for _, n := range s.Names {
						out[n.Name] = true
					}
				}
			}
		}
	}
	return out
}

// Every harness reads one entry file: AGENTS.md. The others only point at it.
func TestKnowledge_OneSmallEntryFile(t *testing.T) {
	if n := strings.Count(readRepo(t, "AGENTS.md"), "\n"); n > entryMaxLines {
		t.Errorf("AGENTS.md has %d lines, over %d: it routes; move content to knowledge/ or playbooks/", n, entryMaxLines)
	}
	for file, want := range map[string]string{"CLAUDE.md": "@AGENTS.md\n", "GEMINI.md": "@./AGENTS.md\n"} {
		if got := readRepo(t, file); got != want {
			t.Errorf("%s must hold only %q", file, want)
		}
	}
}

// headingAnchors are the #anchors GitHub gives the headings of a Markdown file.
func headingAnchors(text string) map[string]bool {
	drop := regexp.MustCompile(`[^\p{L}\p{N} _-]`)
	out := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		if h := strings.TrimLeft(l, "#"); h != l && strings.HasPrefix(h, " ") {
			out[strings.ReplaceAll(drop.ReplaceAllString(strings.ToLower(strings.TrimSpace(h)), ""), " ", "-")] = true
		}
	}
	return out
}

// Every relative link in the knowledge base resolves, to the heading when it names one.
func TestKnowledge_LinksResolve(t *testing.T) {
	for _, rel := range knowledgeFiles(t) {
		for _, m := range mdLink.FindAllStringSubmatch(readRepo(t, rel), -1) {
			target, anchor, _ := strings.Cut(m[1], "#")
			if target == "" || strings.Contains(target, "://") {
				continue
			}
			file := path.Join(path.Dir(rel), target)
			if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(file))); err != nil {
				t.Errorf("%s links to %s, which does not exist", rel, m[1])
			} else if anchor != "" && !headingAnchors(readRepo(t, file))[anchor] {
				t.Errorf("%s links to %s, but %s has no such heading", rel, m[1], file)
			}
		}
	}
}

// Every file the knowledge base cites exists, and every symbol cited is declared in its file.
func TestKnowledge_CitationsResolve(t *testing.T) {
	symbols := map[string]map[string]bool{}
	n := 0
	for _, rel := range knowledgeFiles(t) {
		for _, m := range citation.FindAllStringSubmatch(readRepo(t, rel), -1) {
			n++
			file, sym := m[1], m[2]
			if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(file))); err != nil {
				t.Errorf("%s cites %s, which does not exist", rel, file)
				continue
			}
			if sym == "" {
				continue
			}
			if !strings.HasSuffix(file, ".go") {
				if !strings.Contains(readRepo(t, file), sym) {
					t.Errorf("%s cites %q in %s, which does not hold it", rel, sym, file)
				}
				continue
			}
			if symbols[file] == nil {
				symbols[file] = goSymbols(t, filepath.Join(repoRoot, filepath.FromSlash(file)))
			}
			if !symbols[file][sym] {
				t.Errorf("%s cites %s in %s, which does not declare it", rel, sym, file)
			}
		}
	}
	if n < 100 {
		t.Errorf("only %d citations found: the citation pattern is broken", n)
	}
}

// Every note declares its type, says what it is in one line, and has its type's sections.
func TestKnowledge_NotesFollowTheSchema(t *testing.T) {
	for shelf, typ := range shelves {
		for _, n := range shelfNotes(t, shelf) {
			if n.front.Type != typ {
				t.Errorf("%s: type is %q, want %q", n.rel, n.front.Type, typ)
			}
			if n.front.Description == "" || noteTitle(n.body) == "" {
				t.Errorf("%s needs a description and a # title", n.rel)
			}
			switch n.front.Status {
			case "verified":
				if !regexp.MustCompile(`^[0-9a-f]{8,40}$`).MatchString(n.front.Verified) {
					t.Errorf("%s: a verified note names the commit it was checked against (verified: <sha>)", n.rel)
				}
			case "stub", "stale":
			default:
				t.Errorf("%s: status is %q, want verified, stub or stale", n.rel, n.front.Status)
			}
			if n.front.Status == "stub" {
				continue
			}
			for _, s := range noteSections[typ] {
				if !strings.Contains(n.body, "\n## "+s+"\n") {
					t.Errorf("%s has no `## %s` section", n.rel, s)
				}
			}
		}
	}
}

// Every package under internal/ is on the map: an object card cites a file in it.
func TestKnowledge_EveryPackageHasACard(t *testing.T) {
	var cards strings.Builder
	for _, n := range shelfNotes(t, "objects") {
		cards.WriteString(n.body)
	}
	dirs, err := os.ReadDir(filepath.Join(repoRoot, "internal"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		if d.IsDir() && !strings.Contains(cards.String(), "`internal/"+d.Name()+"/") {
			t.Errorf("internal/%s is on no card in knowledge/objects", d.Name())
		}
	}
}

// Every object card is reachable from the change-impact index.
func TestKnowledge_EffectsNamesEveryObject(t *testing.T) {
	effects := readRepo(t, "knowledge/effects/CONTEXT.md")
	for _, n := range shelfNotes(t, "objects") {
		if !strings.Contains(effects, "(../objects/"+path.Base(n.rel)+")") {
			t.Errorf("knowledge/effects/CONTEXT.md does not name %s", n.rel)
		}
	}
}

// Every test a guarantee, or the threat model, names exists. A guarantee whose test was renamed or
// deleted is a guarantee nobody keeps.
func TestKnowledge_GuaranteeTestsExist(t *testing.T) {
	declared := map[string]bool{}
	def := regexp.MustCompile(`(?m)^(?:func (Test\w+)\(|\s*def (test_\w+)\()`)
	for _, dir := range []string{"internal", "test", "plugin"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !(strings.HasSuffix(p, "_test.go") || strings.HasSuffix(p, ".py")) {
				return err
			}
			raw, err := os.ReadFile(p)
			for _, m := range def.FindAllStringSubmatch(string(raw), -1) {
				declared[m[1]+m[2]] = true
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(rel, text string) int {
		found := testName.FindAllStringSubmatch(text, -1)
		for _, m := range found {
			ok := declared[m[1]]
			for name := range declared {
				ok = ok || m[2] == "*" && strings.HasPrefix(name, m[1])
			}
			if !ok {
				t.Errorf("%s names the test %s%s, which does not exist", rel, m[1], m[2])
			}
		}
		return len(found)
	}
	for _, n := range shelfNotes(t, "guarantees") {
		if check(n.rel, n.body) == 0 {
			t.Errorf("%s names no test", n.rel)
		}
	}
	if check("docs/threat-model.md", readRepo(t, "docs/threat-model.md")) == 0 {
		t.Error("docs/threat-model.md names no test")
	}
}

// Each shelf's _index.md is what its notes say. Rebuild: go test ./test/integration -run Knowledge -update-knowledge
func TestKnowledge_IndexesAreCurrent(t *testing.T) {
	for shelf := range shelves {
		notes := shelfNotes(t, shelf)
		sort.Slice(notes, func(i, j int) bool { return notes[i].rel < notes[j].rel })
		var b strings.Builder
		b.WriteString("<!-- generated from the notes; rebuild: go test ./test/integration -run Knowledge -update-knowledge -->\n")
		fmt.Fprintf(&b, "# %s%s\n\n", strings.ToUpper(shelf[:1]), shelf[1:])
		for _, n := range notes {
			fmt.Fprintf(&b, "- [%s](%s): %s", noteTitle(n.body), path.Base(n.rel), n.front.Description)
			if n.front.Status != "verified" {
				fmt.Fprintf(&b, " (%s)", n.front.Status)
			}
			b.WriteString("\n")
		}
		rel := "knowledge/" + shelf + "/_index.md"
		file := filepath.Join(repoRoot, filepath.FromSlash(rel))
		if *updateKnowledge {
			if err := os.WriteFile(file, []byte(b.String()), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if raw, err := os.ReadFile(file); err != nil || strings.ReplaceAll(string(raw), "\r\n", "\n") != b.String() {
			t.Errorf("%s is out of date; rebuild it: go test ./test/integration -run Knowledge -update-knowledge", rel)
		}
	}
}

// What an agent loads for one question, or for one playbook, stays small.
func TestKnowledge_LoadsStaySmall(t *testing.T) {
	size := func(rel string) int { return len(readRepo(t, rel)) / bytesPerToken }
	entry := size("AGENTS.md")
	hub := size("knowledge/CONTEXT.md")
	for shelf := range shelves {
		index := size("knowledge/" + shelf + "/_index.md")
		for _, n := range shelfNotes(t, shelf) {
			if got := entry + hub + index + size(n.rel); got > walkMaxTokens {
				t.Errorf("reaching %s loads about %d tokens, over %d", n.rel, got, walkMaxTokens)
			}
		}
	}
	for _, rel := range markdownUnder(t, "playbooks") {
		_, inputs, ok := strings.Cut(readRepo(t, rel), "\n## Inputs\n")
		if !ok {
			if path.Base(rel) != "CONTEXT.md" {
				t.Errorf("%s has no `## Inputs` section", rel)
			}
			continue
		}
		inputs, _, _ = strings.Cut(inputs, "\n## ")
		got := entry + size(rel)
		for _, m := range mdLink.FindAllStringSubmatch(inputs, -1) {
			target, _, _ := strings.Cut(m[1], "#")
			got += size(path.Join(path.Dir(rel), target))
		}
		if got > walkMaxTokens {
			t.Errorf("%s with its inputs loads about %d tokens, over %d", rel, got, walkMaxTokens)
		}
	}
}
