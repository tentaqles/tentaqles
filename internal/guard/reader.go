package guard

import (
	"regexp"
	"strings"
)

// word is one word of a command, quotes removed. A command substitution in it reads "$()".
type word struct {
	text string
	// quote is the offset in text where its first quote opened, -1 when it has none.
	quote int
}

// maxGroups is how many groups inside groups are read as such; deeper ones only separate.
const maxGroups = 200

// reader walks a Bash or PowerShell command line once and collects the programs it runs. It
// follows quotes, escapes, $( ) and backticks (in double quotes too), ( ) and { } groups, comments,
// line continuations and redirections, so text is never taken for a command. The hook does not
// know which shell reads the line, and a backtick means other things to each, so callsIn reads a
// line that has one as Bash and as PowerShell.
type reader struct {
	src    string
	ps     bool // a backtick is PowerShell's escape, not Bash's substitution
	pos    int
	calls  []call
	shells int  // shells around this one (bash -c)
	groups int  // groups around this position
	noTick bool // no backtick is left ahead
	noRem  bool // no #> is left ahead
}

// frame is the command list the reader is in: the line, or one group of it.
type frame struct {
	d     *workDir
	end   byte // what closes it: ) } or 0 for the end of the line
	data  bool // a list of values, not commands: a Bash array, a pattern
	words []word
	cur   []byte
	open  bool // cur is a word, even an empty one
	quote int
	drop  bool  // the next word is a redirection's file
	amp   bool  // after PowerShell's call operator: a quoted word is a program
	pipe  []int // the calls since the last separator other than |
	cases int   // case statements open
	named bool  // a program is named already
}

func (r *reader) peek(i int) byte {
	if r.pos+i < len(r.src) {
		return r.src[r.pos+i]
	}
	return 0
}

func (f *frame) add(s string) {
	f.cur, f.open = append(f.cur, s...), true
}

func (f *frame) flush() {
	if f.open && !f.drop {
		f.words = append(f.words, word{string(f.cur), f.quote})
	}
	f.drop = f.drop && !f.open
	f.cur, f.open, f.quote = f.cur[:0], false, -1
}

func (f *frame) first() string {
	if len(f.words) == 0 {
		return ""
	}
	return f.words[0].text
}

// starting reports that no program is named yet: a group here is commands, not an argument.
func (f *frame) starting() bool {
	if f.open || f.named {
		return false
	}
	i, _, _ := skipWrappers(texts(f.words), nil)
	f.named = i < len(f.words)
	return !f.named
}

func texts(ws []word) []string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = w.text
	}
	return out
}

// finish ends the current command at the separator sep.
func (r *reader) finish(f *frame, sep string) {
	f.flush()
	f.drop = false
	switch f.first() {
	case "case":
		f.cases++
	case "esac":
		f.cases--
	}
	if len(f.words) > 0 && !f.data {
		n := len(r.calls)
		r.command(f)
		for ; n < len(r.calls); n++ {
			f.pipe = append(f.pipe, n)
		}
	}
	f.words, f.named, f.amp = f.words[:0], false, sep == "&"
	if sep != "|" {
		f.pipe = f.pipe[:0]
	}
}

// group reads the commands up to end. d is the folder they start in.
func (r *reader) group(d *workDir, end byte, data bool) {
	if r.groups >= maxGroups {
		return
	}
	r.groups++
	r.list(d, end, data)
	r.groups--
}

// sub reads a group whose cd steps end with it.
func (r *reader) sub(f *frame, end byte, data bool) {
	d := *f.d
	r.group(&d, end, data)
}

func (r *reader) list(d *workDir, end byte, data bool) {
	f := &frame{d: d, end: end, data: data, quote: -1}
	for r.pos < len(r.src) {
		ch := r.src[r.pos]
		switch ch {
		case ' ', '\t', '\r':
			f.flush()
			r.pos++
		case '\n', ';':
			r.pos++
			r.finish(f, ";")
		case '|':
			r.pos++
			if r.peek(0) == '|' {
				r.pos++
				r.finish(f, ";")
			} else {
				r.finish(f, "|")
			}
		case '&':
			if r.peek(1) == '>' {
				r.pos++
				r.redirect(f)
				continue
			}
			r.pos++
			if r.peek(0) == '&' {
				r.pos++
				r.finish(f, ";")
			} else {
				r.finish(f, "&")
			}
		case '\\':
			r.escape(f)
		case '\'':
			r.single(f, false)
		case '"':
			r.double(f)
		case '`':
			r.tick(f, false)
		case '$':
			r.dollar(f)
		case '#':
			if f.open {
				f.add("#")
				r.pos++
			} else if i := strings.IndexByte(r.src[r.pos:], '\n'); i >= 0 {
				r.pos += i
			} else {
				r.pos = len(r.src)
			}
		case '<', '>':
			r.redirect(f)
		case '(':
			r.paren(f)
		case ')':
			r.pos++
			f.flush()
			if f.first() == "esac" {
				f.cases--
				f.words = f.words[:0]
				f.named = false
			}
			if end == ')' && f.cases <= 0 && f.first() != "case" {
				r.finish(f, ";")
				return
			}
			// it closes nothing: a case pattern (aws|gcp), which names no program
			if f.first() == "case" {
				f.cases++
			}
			for _, n := range f.pipe {
				r.calls[n].Name = ""
			}
			f.words, f.pipe, f.named = f.words[:0], f.pipe[:0], false
		case '{':
			r.brace(f)
		case '}':
			r.pos++
			r.finish(f, ";")
			if end == '}' {
				return
			}
		default:
			f.add(r.src[r.pos : r.pos+1])
			r.pos++
		}
	}
	r.finish(f, ";")
}

// escape reads a backslash outside quotes. It escapes a quote, a space or a separator; before
// anything else it is part of a Windows path.
func (r *reader) escape(f *frame) {
	next := r.peek(1)
	if !f.open && (next == '\n' || next == '\r' && r.peek(2) == '\n') {
		r.pos += 2 // a continued line
		if next == '\r' {
			r.pos++
		}
		return
	}
	switch {
	case next == '\n' || next == '\r' || next == 0, next == ';' && f.open: // cd C:\x\; git push
		f.add(`\`)
		r.pos++
	case strings.IndexByte("\"' \\|&;()<>{}`$#", next) >= 0:
		f.add(string(next))
		r.pos += 2
	default:
		f.add(`\`)
		r.pos++
	}
}

func (f *frame) quoted() {
	if f.quote < 0 {
		f.quote = len(f.cur)
	}
	f.open = true
}

func (r *reader) single(f *frame, ansi bool) {
	f.quoted()
	for r.pos++; r.pos < len(r.src); r.pos++ {
		switch ch := r.src[r.pos]; {
		case ch == '\'':
			r.pos++
			return
		case ansi && ch == '\\' && r.pos+1 < len(r.src):
			r.pos++
			f.add(r.src[r.pos : r.pos+1])
		default:
			f.add(r.src[r.pos : r.pos+1])
		}
	}
}

func (r *reader) double(f *frame) {
	f.quoted()
	start := len(f.cur)
	for r.pos++; r.pos < len(r.src); {
		ch, next := r.src[r.pos], r.peek(1)
		switch {
		case ch == '"':
			r.pos++
			return
		case ch == '\\' && next == '"' && isDrive(f.cur[start:]) && strings.IndexByte("\x00 \t\r\n;|)", r.peek(2)) >= 0:
			f.add(`\`) // PowerShell's "C:\work\": the quote closes
			r.pos += 2
			return
		case ch == '\\' && next != 0 && strings.IndexByte("\"\\$`", next) >= 0:
			f.add(string(next))
			r.pos += 2
		case ch == '\\' && next == '\n':
			r.pos += 2
		case ch == '`':
			r.tick(f, true)
		case ch == '$' && next == '(':
			r.dollar(f)
		default:
			f.add(r.src[r.pos : r.pos+1])
			r.pos++
		}
	}
}

// isDrive reports text that starts as a Windows path, C:\x.
func isDrive(b []byte) bool { return len(b) > 2 && b[1] == ':' && b[2] == '\\' }

// tick reads a backtick: PowerShell's escape, or Bash's `command`. A line it ends goes on.
func (r *reader) tick(f *frame, quoted bool) {
	r.pos++
	if !quoted && !f.open && (r.peek(0) == '\n' || r.peek(0) == '\r' && r.peek(1) == '\n') {
		r.pos += 1 + strings.IndexByte(r.src[r.pos:], '\n')
		return
	}
	if r.ps {
		if r.pos < len(r.src) {
			f.add(r.src[r.pos : r.pos+1])
			r.pos++
		}
		return
	}
	if r.noTick {
		return
	}
	// Bash takes one level of backslashes out of the command first: \` nests another
	body, i := []byte{}, r.pos
	for ; i < len(r.src) && r.src[i] != '`'; i++ {
		if r.src[i] == '\\' && i+1 < len(r.src) && (strings.IndexByte("\\`$", r.src[i+1]) >= 0 || quoted && r.src[i+1] == '"') {
			i++
		}
		body = append(body, r.src[i])
	}
	if i >= len(r.src) {
		r.noTick = true // nothing closes it
		return
	}
	r.pos = i + 1
	if r.groups < maxGroups {
		in := &reader{src: string(body), shells: r.shells, groups: r.groups + 1}
		d := *f.d
		in.list(&d, 0, false)
		r.calls = append(r.calls, in.calls...)
	}
	f.add("$()")
}

// dollar reads $( ), ${ }, $'...' and $"..."; any other $ is part of the word.
func (r *reader) dollar(f *frame) {
	switch r.peek(1) {
	case '(':
		r.pos += 2
		r.sub(f, ')', false)
		f.add("$()")
	case '{':
		depth, from := 0, r.pos
		for r.pos++; r.pos < len(r.src); r.pos++ {
			if c := r.src[r.pos]; c == '{' {
				depth++
			} else if c == '}' {
				if depth--; depth == 0 {
					r.pos++
					break
				}
			}
		}
		f.add(r.src[from:r.pos])
	case '\'':
		r.pos++
		r.single(f, true)
	case '"':
		r.pos++
		r.double(f)
	default:
		f.add("$")
		r.pos++
	}
}

// redirect reads a redirection and leaves its file out of the words. <( ) and >( ) are arguments.
func (r *reader) redirect(f *frame) {
	if r.src[r.pos] == '<' && r.peek(1) == '#' && !r.noRem {
		if i := strings.Index(r.src[r.pos:], "#>"); i > 0 { // PowerShell's <# comment #>
			r.pos += i + 2
			return
		}
		r.noRem = true
	}
	if r.peek(1) == '(' {
		r.pos += 2
		r.sub(f, ')', false)
		f.add("$()")
		return
	}
	if strings.Trim(string(f.cur), "0123456789*") == "" && f.quote < 0 {
		f.cur, f.open = f.cur[:0], false // the 2 of 2>
	}
	f.flush()
	for r.pos < len(r.src) && strings.IndexByte("<>&|", r.src[r.pos]) >= 0 {
		r.pos++
	}
	f.drop = true
}

var (
	bashArray = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\+?=$`)
	emptyArgs = regexp.MustCompile(`^\([ \t]*\)`)
)

func (r *reader) paren(f *frame) {
	if len(f.words) == 0 && f.open {
		if m := emptyArgs.FindString(r.src[r.pos:min(len(r.src), r.pos+64)]); m != "" { // aws() { ... }
			r.pos += len(m)
			f.cur, f.open = f.cur[:0], false
			return
		}
	}
	r.pos++
	cur, last := string(f.cur), ""
	if n := len(f.words); n > 0 {
		last = f.words[n-1].text
	}
	// values, not commands: CLIS=(aws gcp), [[ $x =~ ^(aws|gcp)$ ]], !(aws|gcp)
	data := bashArray.MatchString(cur) || last == "=~" || strings.HasSuffix(cur, "!")
	if f.starting() {
		r.sub(f, ')', f.data)
		return
	}
	r.sub(f, ')', data || f.data)
	f.add("$()")
}

// brace reads {a,b} and {} as part of a word, and { ... } as a block of commands.
func (r *reader) brace(f *frame) {
	rest := r.src[r.pos:min(len(r.src), r.pos+256)]
	if i := strings.IndexAny(rest, " \t\r\n;}"); i > 0 && rest[i] == '}' {
		f.add(rest[:i+1])
		r.pos += i + 1
		return
	}
	r.pos++
	f.flush()
	if len(f.words) == 1 {
		f.words = f.words[:0] // a label of PowerShell's switch: aws { ... }
	}
	r.finish(f, ";")
	r.group(f.d, '}', f.data)
}

var (
	psAssign = regexp.MustCompile(`^(?:\[[^\]]+\]+)?\$[A-Za-z_][\w:.]*(?:([+]?=)|$)`)
	psOp     = regexp.MustCompile(`(?i)^-(?:not|i|c)?(?:in|eq|ne|match|like|contains|replace|split|join|f)$`)
)

// afterAssign returns the words after a PowerShell assignment: the command of $x = vercel ls.
func afterAssign(ws []word) []word {
	if len(ws) == 0 || ws[0].quote == 0 {
		return ws
	}
	m := psAssign.FindStringSubmatchIndex(ws[0].text)
	if m == nil {
		return ws
	}
	if m[2] < 0 { // $x = ...
		if len(ws) > 1 && (ws[1].text == "=" || ws[1].text == "+=") {
			return ws[2:]
		}
		return ws
	}
	rest := word{ws[0].text[m[1]:], ws[0].quote - m[1]} // $x=...
	if rest.text == "" && rest.quote < 0 {
		return ws[1:]
	}
	return append([]word{rest}, ws[1:]...)
}

// command records the program the frame's words run.
func (r *reader) command(f *frame) {
	ws := afterAssign(f.words)
	words := texts(ws)
	i, gitDir, chdir := skipWrappers(words, nil)
	ws, words = ws[i:], words[i:]
	switch {
	case len(words) == 0:
		return
	case len(words) > 1 && words[1] == "=": // a key of @{ aws = 'cloud' }
		return
	case ws[0].quote == 0 && !(f.amp && i == 0) && (len(words) == 1 || psOp.MatchString(words[1])):
		return // a PowerShell string: 'aws' | Set-Content x, 'aws' -in $list
	}
	if cdWords[strings.ToLower(words[0])] {
		f.d.cd(words)
		return
	}
	if inner, ok := nestedCommand(words); ok {
		if r.shells < maxShellDepth {
			r.calls = append(r.calls, readAs(r.ps, inner, *f.d, r.shells+1)...)
		}
		return
	}
	c := call{Name: progName(words[0]), Args: append([]string{}, words[1:]...)}
	at := f.d.place
	if c.Name == "git" {
		inv, ok := ParseGitWords(words)
		c.Git = inv
		c.Local = !ok || isReadOnlySegment(inv.Sub, inv.Args) || // !ok: git alone or git --version
			len(inv.Args) > 0 && (inv.Args[0] == "--help" || inv.Args[0] == "-h")
		for _, dir := range inv.Dirs {
			at = at.join(dir)
		}
		gitDir = gitDir || inv.GitDirOverride
	} else {
		c.Local = asksForHelp(c.Args)
	}
	c.Dir, c.DirUnknown = at.dir, at.unknown || gitDir || chdir
	r.calls = append(r.calls, c)
}

// progName is the program w names. A file of the project (./bin/stripe, scripts\aws.ps1) is not the
// CLI of that name; one that npm installed there is, and so is one in a folder a variable names.
func progName(w string) string {
	p := strings.ReplaceAll(w, `\`, "/")
	i := strings.LastIndex(p, "/")
	own := i > 0 && !absStep(w) && (w[0] != '$' || strings.HasPrefix(strings.ToLower(w), "$psscriptroot"))
	if own && !strings.HasSuffix(p[:i], "node_modules/.bin") && !IsGitWord(w) {
		return strings.ToLower(p)
	}
	return BaseName(w)
}

// hereString is a PowerShell here-string, @'...'@ or @"..."@: text, not commands.
var hereString = regexp.MustCompile(`(?s)@'\r?\n.*?\n'@|@"\r?\n.*?\n"@`)

func callsIn(command string, d workDir, shells int) []call {
	out := readAs(false, command, d, shells)
	if strings.IndexByte(command, '`') >= 0 {
		out = append(out, readAs(true, command, d, shells)...) // a call either shell would run counts
	}
	return out
}

func readAs(ps bool, command string, d workDir, shells int) []call {
	r := &reader{src: hereString.ReplaceAllString(blankHeredocBodies(command), "''"), ps: ps, shells: shells}
	r.list(&d, 0, false)
	out := r.calls[:0]
	for _, c := range r.calls {
		if c.Name != "" {
			out = append(out, c)
		}
	}
	return out
}
