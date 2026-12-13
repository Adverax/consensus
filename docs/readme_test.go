package docs

// The checks of README.md (task readme, A-04). They read README.md and only the
// repository files that the rules name: Makefile, docker-compose.yml,
// .gitignore, the non-test Go files of cmd/ and internal/. They use the Go
// standard library, no network and no child process. Each message names the
// section or the defect.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// ---- README as text ----------------------------------------------------------

type rdLine struct {
	no     int
	text   string
	fence  bool // the line is a fence line (``` or ~~~)
	fenced bool // the line is inside a fenced block
}

type rdSection struct {
	name  string
	lines []rdLine
}

type readme struct {
	text     string
	lines    []rdLine
	sections []rdSection // level-2 sections, in order
	headings []string    // the text of each heading of any level outside fenced blocks
}

var (
	rdHeadingRe = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*#*\s*$`)
	rdFenceRe   = regexp.MustCompile("^ *(`{3,}|~{3,})(.*)$")
)

// rdFenceOf returns the fence run of a line (for example "```" or "~~~~") and
// the text after it. A fence of backticks has no backtick in the text after it.
func rdFenceOf(s string) (run, rest string, ok bool) {
	m := rdFenceRe.FindStringSubmatch(s)
	if m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`")) {
		return "", "", false
	}
	return m[1], m[2], true
}

func loadReadme(t *testing.T) *readme {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot, "README.md"))
	if err != nil {
		t.Fatalf("README.md cannot be read: %v", err)
	}
	r := &readme{text: string(data)}
	open := "" // the opening fence run, while inside a fenced block
	cur := -1
	for i, s := range strings.Split(r.text, "\n") {
		l := rdLine{no: i + 1, text: strings.TrimRight(s, "\r")}
		run, rest, isFence := rdFenceOf(l.text)
		switch {
		case open == "" && isFence:
			open, l.fence = run, true
		case open != "":
			// A fence closes only with the same character, at least as long as
			// the opening run, and with no text after it.
			if isFence && run[0] == open[0] && len(run) >= len(open) && strings.TrimSpace(rest) == "" {
				open, l.fence = "", true
			} else {
				l.fenced = true
			}
		}
		r.lines = append(r.lines, l)
		if !l.fence && !l.fenced {
			if m := rdHeadingRe.FindStringSubmatch(l.text); m != nil {
				r.headings = append(r.headings, m[1])
			}
			if name, ok := strings.CutPrefix(l.text, "## "); ok {
				r.sections = append(r.sections, rdSection{name: strings.TrimSpace(name)})
				cur = len(r.sections) - 1
				continue
			}
		}
		if cur >= 0 {
			r.sections[cur].lines = append(r.sections[cur].lines, l)
		}
	}
	return r
}

// section returns the first level-2 section with the name; the test stops if it is missing.
func (r *readme) section(t *testing.T, name string) rdSection {
	t.Helper()
	for _, s := range r.sections {
		if strings.EqualFold(s.name, name) {
			return s
		}
	}
	t.Fatalf("README has no section %q (a line that starts with \"## \" outside a fenced block)", name)
	return rdSection{}
}

// flat is the text of the section with each run of white space joined to one
// space, so that a phrase cannot hide across a line break.
func (s rdSection) flat() string {
	var b strings.Builder
	for _, l := range s.lines {
		b.WriteString(l.text + " ")
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func rdContains(flat, word string) bool {
	return strings.Contains(strings.ToLower(flat), strings.ToLower(word))
}

// ---- commands ------------------------------------------------------------------

type rdCmd struct {
	no       int
	raw      string
	tokens   []string
	template bool
}

var (
	rdPlaceRe    = regexp.MustCompile(`<[^<>]+>`)
	rdOptionRe   = regexp.MustCompile(`\[[^\]]*\]`)
	rdMakeLineRe = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.-]*)\s*:($|[^=])`)
	rdEventLogRe = regexp.MustCompile(`"event":"([^"]*)"`)
	rdCurlRe     = regexp.MustCompile(`^http://127\.0\.0\.1:2700[0-3]/status$`)
	rdDigitsRe   = regexp.MustCompile(`^[0-9]+$`)
)

// rdCut cuts a command line at the first >, |, ; or && outside quotes. A "|"
// inside a token (for example quick|full) is a character of the token.
func rdCut(s string) string {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '|' && i > 0 && i+1 < len(s) && !strings.ContainsRune(" |", rune(s[i-1])) && !strings.ContainsRune(" |", rune(s[i+1])):
			// inside a token
		case c == '>' || c == '|' || c == ';':
			return s[:i]
		case c == '&' && i+1 < len(s) && s[i+1] == '&':
			return s[:i]
		}
	}
	return s
}

func rdMakeCmd(no int, raw string) rdCmd {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "$ ")
	first := rdCut(s) // the template decision uses the first part only
	template := rdPlaceRe.MatchString(first) || rdOptionRe.MatchString(first) || strings.Contains(first, "|")
	return rdCmd{no: no, raw: s, tokens: strings.Fields(first), template: template}
}

// commandsOf lists the command lines: each line in a fenced block, and each
// inline code span.
func commandsOf(lines []rdLine) []rdCmd {
	var out []rdCmd
	for _, l := range lines {
		switch {
		case l.fence:
		case l.fenced:
			if strings.TrimSpace(l.text) != "" {
				out = append(out, rdMakeCmd(l.no, l.text))
			}
		default:
			for _, m := range spanRe.FindAllStringSubmatch(l.text, -1) {
				out = append(out, rdMakeCmd(l.no, m[1]))
			}
		}
	}
	return out
}

func (r *readme) commands() []rdCmd { return commandsOf(r.lines) }

func (c rdCmd) starts(prefix ...string) bool {
	return len(c.tokens) >= len(prefix) && slices.Equal(c.tokens[:len(prefix)], prefix)
}

func (c rdCmd) equals(words ...string) bool { return slices.Equal(c.tokens, words) }

// hasCommand tells if one of the commands (not a template) starts with the prefix.
func rdHasStart(cmds []rdCmd, prefix ...string) bool {
	for _, c := range cmds {
		if !c.template && c.starts(prefix...) {
			return true
		}
	}
	return false
}

func rdHasEqual(cmds []rdCmd, words ...string) bool {
	for _, c := range cmds {
		if !c.template && c.equals(words...) {
			return true
		}
	}
	return false
}

// ---- links and paths -----------------------------------------------------------

type rdLink struct {
	no     int
	target string
}

var (
	// An inline link: a target, then an optional title in "...", '...' or (...).
	rdInlineLinkRe = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)>?(?:\s+(?:"[^"]*"|'[^']*'|\([^)]*\)))?\s*\)`)
	rdRefDefRe     = regexp.MustCompile(`^ {0,3}\[[^\]]+\]:\s*<?([^\s>]+)>?`)
)

// linksOf lists the link targets outside fenced blocks: inline links and reference definitions.
func linksOf(lines []rdLine) []rdLink {
	var out []rdLink
	for _, l := range lines {
		if l.fence || l.fenced {
			continue
		}
		for _, m := range rdInlineLinkRe.FindAllStringSubmatch(l.text, -1) {
			out = append(out, rdLink{l.no, m[1]})
		}
		if m := rdRefDefRe.FindStringSubmatch(l.text); m != nil {
			out = append(out, rdLink{l.no, m[1]})
		}
	}
	return out
}

func rdIsURL(target string) bool {
	return strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:")
}

// rdLinkPath removes the #fragment of a relative link.
func rdLinkPath(target string) string {
	p, _, _ := strings.Cut(target, "#")
	return p
}

// rdPathTokens cuts a text into the tokens of paths: maximal runs of ASCII
// letters, digits and "/ - _ .", without a leading "./" and without trailing dots.
func rdPathTokens(s string) []string {
	var out []string
	var b strings.Builder
	flush := func() {
		tok := strings.TrimRight(strings.TrimPrefix(b.String(), "./"), ".")
		b.Reset()
		if tok != "" {
			out = append(out, tok)
		}
	}
	for _, c := range s {
		if c < 128 && (unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune("/-_.", c)) {
			b.WriteRune(c)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func rdIsDir(rel string) bool {
	st, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	return err == nil && st.IsDir()
}

// rdIgnored tells if a path matches a pattern of .gitignore. It supports the
// forms of that file: a name, a path with a "/" at the start or in the middle
// (anchored to the root), a trailing "/", and "*". It returns the pattern.
func rdIgnored(t *testing.T, rel string) (string, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot, ".gitignore"))
	if err != nil {
		t.Fatalf(".gitignore cannot be read: %v", err)
	}
	comps := strings.Split(rel, "/")
	for _, line := range strings.Split(string(data), "\n") {
		pat := strings.TrimSpace(line)
		if pat == "" || strings.HasPrefix(pat, "#") {
			continue
		}
		if strings.HasPrefix(pat, "!") {
			t.Fatalf(".gitignore pattern %q has a form that the README check does not support", pat)
		}
		dirOnly := strings.HasSuffix(pat, "/")
		pat = strings.TrimSuffix(pat, "/")
		anchored := strings.Contains(pat, "/")
		pat = strings.TrimPrefix(pat, "/")
		for i := range comps {
			cand := comps[i]
			if anchored {
				cand = strings.Join(comps[:i+1], "/")
			}
			if ok, _ := path.Match(pat, cand); !ok {
				continue
			}
			if dirOnly && i == len(comps)-1 && !rdIsDir(rel) {
				continue
			}
			return line, true
		}
	}
	return "", false
}

func rdAnchor(h string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(h) {
		switch {
		case unicode.IsLetter(c) || unicode.IsDigit(c) || c == '-' || c == '_':
			b.WriteRune(c)
		case c == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

// ---- files of the repository ---------------------------------------------------

func rdRead(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("%s cannot be read: %v", rel, err)
	}
	return string(data)
}

// rdNonTestGoFiles lists the non-test .go files of one directory (not its subdirectories).
func rdNonTestGoFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(dir)))
	if err != nil {
		t.Fatalf("directory %s cannot be read: %v", dir, err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
			out = append(out, dir+"/"+e.Name())
		}
	}
	return out
}

// rdPackages lists the directories cmd/** and internal/** that have a non-test .go file.
func rdPackages(t *testing.T) []string {
	t.Helper()
	set := map[string]bool{}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
				rel, err := filepath.Rel(repoRoot, filepath.Dir(p))
				if err != nil {
					return err
				}
				set[filepath.ToSlash(rel)] = true
			}
			return nil
		})
		if err != nil {
			t.Fatalf("the directory %s cannot be scanned: %v", top, err)
		}
	}
	var out []string
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func rdMakeTargets(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, l := range strings.Split(rdRead(t, "Makefile"), "\n") {
		if m := rdMakeLineRe.FindStringSubmatch(l); m != nil {
			out[m[1]] = true
		}
	}
	return out
}

var rdEventRe = regexp.MustCompile(`"event",\s*"([A-Za-z0-9_]+)"`)

// rdNodeEvents lists the values of the "event" attribute of log lines in the non-test files of internal/node.
func rdNodeEvents(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, f := range rdNonTestGoFiles(t, "internal/node") {
		for _, m := range rdEventRe.FindAllStringSubmatch(rdRead(t, f), -1) {
			out[m[1]] = true
		}
	}
	return out
}

// rdScenarioNames lists the values of the constants Scenario* in the non-test files of internal/sim.
func rdScenarioNames(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, f := range rdNonTestGoFiles(t, "internal/sim") {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(repoRoot, filepath.FromSlash(f)), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s cannot be parsed: %v", f, err)
		}
		for _, d := range file.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, s := range gd.Specs {
				vs := s.(*ast.ValueSpec)
				for i, n := range vs.Names {
					if !strings.HasPrefix(n.Name, "Scenario") || i >= len(vs.Values) {
						continue
					}
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if v, err := strconv.Unquote(lit.Value); err == nil {
							out[v] = true
						}
					}
				}
			}
		}
	}
	return out
}

// ---- the usage constant of consensusctl ----------------------------------------

type rdForm struct {
	line       string
	words      []string        // the subcommand words
	flags      map[string]bool // flag name -> takes a value
	required   map[string]bool // flag name -> the flag is outside [...] in the line
	positional int
}

// rdWord is a word of a usage line, without its brackets.
type rdWord struct {
	text     string
	optional bool // the word is inside [...]
}

func rdEvalString(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.ParenExpr:
		return rdEvalString(e.X)
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok1 := rdEvalString(e.X)
		b, ok2 := rdEvalString(e.Y)
		return a + b, ok1 && ok2
	}
	return "", false
}

func rdUsageForms(t *testing.T) []rdForm {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(repoRoot, "cmd", "consensusctl", "main.go"), nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("cmd/consensusctl/main.go cannot be parsed: %v", err)
	}
	usage := ""
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range gd.Specs {
			if vs, ok := s.(*ast.ValueSpec); ok && len(vs.Names) == 1 && vs.Names[0].Name == "usage" && len(vs.Values) == 1 {
				usage, _ = rdEvalString(vs.Values[0])
			}
		}
	}
	if usage == "" {
		t.Fatal("cmd/consensusctl/main.go has no constant usage that the README check can read")
	}
	var forms []rdForm
	for _, line := range strings.Split(usage, "\n") {
		s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "usage:"))
		s = strings.TrimSpace(strings.TrimPrefix(s, "consensusctl"))
		if s == "" {
			continue
		}
		var toks []rdWord
		depth := 0
		for _, w := range strings.Fields(s) {
			toks = append(toks, rdWord{text: strings.Trim(w, "[]"), optional: depth > 0 || strings.HasPrefix(w, "[")})
			depth += strings.Count(w, "[") - strings.Count(w, "]")
		}
		f := rdForm{line: line, flags: map[string]bool{}, required: map[string]bool{}}
		i := 0
		for i < len(toks) && !strings.HasPrefix(toks[i].text, "-") && !strings.HasPrefix(toks[i].text, "<") {
			f.words = append(f.words, toks[i].text)
			i++
		}
		for ; i < len(toks); i++ {
			switch tok := toks[i]; {
			case strings.HasPrefix(tok.text, "--"):
				name := strings.TrimPrefix(tok.text, "--")
				takes := i+1 < len(toks) && strings.HasPrefix(toks[i+1].text, "<")
				f.flags[name] = takes
				f.required[name] = !tok.optional
				if takes {
					i++
				}
			case strings.HasPrefix(tok.text, "<"):
				f.positional++
			}
		}
		forms = append(forms, f)
	}
	return forms
}

// rdCheckCtl returns the problem of one bin/consensusctl command, or "".
func rdCheckCtl(forms []rdForm, c rdCmd) string {
	rest := c.tokens[1:]
	var best *rdForm
	for i := range forms {
		f := &forms[i]
		if len(rest) >= len(f.words) && slices.Equal(rest[:len(f.words)], f.words) && (best == nil || len(f.words) > len(best.words)) {
			best = f
		}
	}
	if best == nil {
		return "no line of the usage constant has this subcommand"
	}
	args := rest[len(best.words):]
	pos := 0
	seen := map[string]bool{}
	for i := 0; i < len(args); i++ {
		tok := args[i]
		if strings.HasPrefix(tok, "-") && len(tok) > 1 {
			if pos > 0 {
				return fmt.Sprintf("the flag %s comes after a positional argument (flags come first)", tok)
			}
			name, _, hasVal := strings.Cut(strings.TrimLeft(tok, "-"), "=")
			takes, known := best.flags[name]
			if !known {
				return fmt.Sprintf("the flag %s is not in the usage line %q", tok, strings.TrimSpace(best.line))
			}
			seen[name] = true
			if takes && !hasVal {
				i++
				if i >= len(args) {
					return fmt.Sprintf("the flag %s has no value", tok)
				}
			}
			continue
		}
		pos++
	}
	for _, name := range slices.Sorted(maps.Keys(best.required)) {
		if best.required[name] && !seen[name] {
			return fmt.Sprintf("the required flag --%s of the usage line %q is missing", name, strings.TrimSpace(best.line))
		}
	}
	if pos != best.positional {
		return fmt.Sprintf("it has %d positional arguments, the usage line %q has %d", pos, strings.TrimSpace(best.line), best.positional)
	}
	return ""
}

// ---- AC-01 ---------------------------------------------------------------------

var rdRequired = []string{"Fault model", "Architecture", "Run a cluster", "Repeat a Byzantine scenario", "Limits", "Out of scope"}

func TestReadme_Sections(t *testing.T) {
	r := loadReadme(t)
	last := -1
	for _, name := range rdRequired {
		var at []int
		for i, s := range r.sections {
			if strings.EqualFold(s.name, name) {
				at = append(at, i)
			}
		}
		switch len(at) {
		case 0:
			t.Errorf("README: the level-2 section %q is missing (a line \"## %s\" outside a fenced block)", name, name)
			continue
		case 1:
		default:
			t.Errorf("README: the section %q appears %d times, want one", name, len(at))
		}
		if at[0] < last {
			t.Errorf("README: the section %q is out of order (order: %s)", name, strings.Join(rdRequired, ", "))
		}
		last = max(last, at[0])
		if r.sections[at[0]].flat() == "" {
			t.Errorf("README: the section %q has no text", name)
		}
	}
}

// ---- AC-02 (words) -------------------------------------------------------------

func TestReadme_FaultModel(t *testing.T) {
	sec := loadReadme(t).section(t, "Fault model")
	flat := sec.flat()
	for _, w := range []string{"3f+1", "GST", "Agreement", "Validity", "Integrity", "Liveness", "ed25519", "Evidence", "fsync"} {
		if !rdContains(flat, w) {
			t.Errorf("README section \"Fault model\": the word %q is missing", w)
		}
	}
}

// ---- AC-03 ---------------------------------------------------------------------

func TestReadme_Architecture(t *testing.T) {
	r := loadReadme(t)
	sec := r.section(t, "Architecture")

	var blocks int
	var diagram strings.Builder
	in := false
	for _, l := range sec.lines {
		switch {
		case l.fence && !in:
			in = true
			blocks++
		case l.fence:
			in = false
		case l.fenced:
			diagram.WriteString(l.text + "\n")
		}
	}
	if blocks != 1 {
		t.Errorf("README section \"Architecture\": it has %d fenced code blocks, want exactly one (the diagram)", blocks)
	}
	named := map[string]bool{}
	for _, tok := range rdPathTokens(diagram.String()) {
		named[tok] = true
	}
	for _, pkg := range rdPackages(t) {
		if !named[pkg] {
			t.Errorf("README section \"Architecture\": the diagram does not name %s by its full path", pkg)
		}
	}

	var all strings.Builder
	for _, l := range sec.lines {
		all.WriteString(l.text + "\n")
	}
	seen := map[string]bool{}
	for _, tok := range rdPathTokens(all.String()) {
		if (strings.HasPrefix(tok, "internal/") || strings.HasPrefix(tok, "cmd/")) && !seen[tok] {
			seen[tok] = true
			if !rdIsDir(tok) {
				t.Errorf("README section \"Architecture\": it names %s, which is not a directory of the repository", tok)
			}
		}
	}

	found := false
	for _, ln := range linksOf(sec.lines) {
		if rdLinkPath(ln.target) == "docs/spec-map.md" {
			found = true
		}
	}
	if !found {
		t.Error("README section \"Architecture\": it has no link to docs/spec-map.md")
	}
}

// ---- AC-04 ---------------------------------------------------------------------

func TestReadme_RunCluster(t *testing.T) {
	r := loadReadme(t)
	sec := r.section(t, "Run a cluster")
	cmds := commandsOf(sec.lines)
	flat := sec.flat()

	for _, c := range [][]string{{"make", "demo"}, {"docker", "compose", "up", "--build"}, {"docker", "compose", "down", "-v"}} {
		if !rdHasEqual(cmds, c...) {
			t.Errorf("README section \"Run a cluster\": the command %q is missing", strings.Join(c, " "))
		}
	}

	events := rdNodeEvents(t)
	for _, w := range []string{"equivocation_detected", "decided", "27000"} {
		if !rdContains(flat, w) {
			t.Errorf("README section \"Run a cluster\": the string %q is missing", w)
		}
	}
	for _, ev := range []string{"equivocation_detected", "decided"} {
		if !events[ev] {
			t.Errorf("README section \"Run a cluster\": %q is not a value of the event attribute of a log line in internal/node", ev)
		}
	}
	if !rdMakeTargets(t)["demo"] {
		t.Error("README section \"Run a cluster\": the Makefile has no target demo")
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "docker-compose.yml")); err != nil {
		t.Error("README section \"Run a cluster\": docker-compose.yml does not exist")
	}
	port := false
	for _, f := range rdNonTestGoFiles(t, "cmd/consensusctl") {
		if strings.Contains(rdRead(t, f), "27000") {
			port = true
		}
	}
	if !port {
		t.Error("README section \"Run a cluster\": 27000 is not the default HTTP port in cmd/consensusctl")
	}

	for _, sub := range [][]string{{"put"}, {"get"}, {"status"}, {"evidence", "list"}, {"evidence", "verify"}} {
		prefix := append([]string{"bin/consensusctl"}, sub...)
		if !rdHasStart(cmds, prefix...) {
			t.Errorf("README section \"Run a cluster\": no command starts with %q", strings.Join(prefix, " "))
		}
	}

	curl := false
	for _, c := range cmds {
		if c.template || !c.starts("curl") {
			continue
		}
		for _, tok := range c.tokens {
			if rdCurlRe.MatchString(strings.Trim(tok, `'"`)) {
				curl = true
			}
		}
	}
	if !curl {
		t.Error("README section \"Run a cluster\": no curl command to http://127.0.0.1:27000/status (or a port up to 27003)")
	}
}

// TestReadme_Commands checks the commands of the whole README against the code.
func TestReadme_Commands(t *testing.T) {
	r := loadReadme(t)
	cmds := r.commands()

	forms := rdUsageForms(t)
	for _, c := range cmds {
		if !c.template && c.starts("bin/consensusctl") && len(c.tokens) > 1 {
			if msg := rdCheckCtl(forms, c); msg != "" {
				t.Errorf("README line %d: the command %q does not agree with the usage constant of cmd/consensusctl: %s", c.no, c.raw, msg)
			}
		}
	}

	events := rdNodeEvents(t)
	for _, l := range r.lines {
		for _, m := range rdEventLogRe.FindAllStringSubmatch(l.text, -1) {
			if !events[m[1]] {
				t.Errorf("README line %d: the log search names the event %q, which is not an event value in internal/node", l.no, m[1])
			}
		}
	}

	targets := rdMakeTargets(t)
	for _, c := range cmds {
		if c.template || !c.starts("make") {
			continue
		}
		for _, tok := range c.tokens[1:] {
			if strings.Contains(tok, "=") || strings.HasPrefix(tok, "-") {
				continue
			}
			if !targets[tok] {
				t.Errorf("README line %d: the command %q names the make target %q, which the Makefile does not declare", c.no, c.raw, tok)
			}
		}
	}
}

// ---- AC-05 ---------------------------------------------------------------------

var rdScenarios = []string{"sf1-equivocating-proposer", "sf2-double-vote", "sf3-silent", "sf4-bad-signatures", "sf5-partition", "sf6-crash-restart"}

// rdScenarioArg returns the token after -scenario of a command.
func rdScenarioArg(c rdCmd) (name string, has bool, ok bool) {
	for i, tok := range c.tokens {
		if tok == "-scenario" {
			if i+1 < len(c.tokens) {
				return c.tokens[i+1], true, true
			}
			return "", true, false
		}
	}
	return "", false, false
}

func TestReadme_Scenarios(t *testing.T) {
	r := loadReadme(t)
	sec := r.section(t, "Repeat a Byzantine scenario")
	known := rdScenarioNames(t)

	for _, c := range r.commands() {
		if c.template {
			continue
		}
		name, has, ok := rdScenarioArg(c)
		switch {
		case !has:
		case !ok:
			t.Errorf("README line %d: the command %q has -scenario with no name", c.no, c.raw)
		case !known[name]:
			t.Errorf("README line %d: the command %q names the scenario %q, which is not a scenario name constant in internal/sim", c.no, c.raw, name)
		}
	}

	cmds := commandsOf(sec.lines)
	for _, want := range rdScenarios {
		named, form := false, false
		for _, c := range cmds {
			if c.template {
				continue
			}
			if name, _, ok := rdScenarioArg(c); ok && name == want {
				named = true
				if len(c.tokens) == 8 && slices.Equal(c.tokens[:5], []string{"go", "run", "-buildvcs=true", "./cmd/sim", "-seed"}) &&
					rdDigitsRe.MatchString(c.tokens[5]) && c.tokens[6] == "-scenario" {
					form = true
				}
			}
		}
		if !named {
			t.Errorf("README section \"Repeat a Byzantine scenario\": no command has -scenario %s", want)
		}
		if !form {
			t.Errorf("README section \"Repeat a Byzantine scenario\": no command of the form go run -buildvcs=true ./cmd/sim -seed <digits> -scenario %s", want)
		}
		if !known[want] {
			t.Errorf("README section \"Repeat a Byzantine scenario\": %s is not a scenario name constant in internal/sim", want)
		}
	}

	if !rdContains(sec.flat(), "0 pass, 1 invariant failure, 2 usage or internal error") {
		t.Error("README section \"Repeat a Byzantine scenario\": the exit-code text \"0 pass, 1 invariant failure, 2 usage or internal error\" is missing")
	}
}

// ---- AC-06 ---------------------------------------------------------------------

var rdListItemRe = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+\S`)

func TestReadme_Limits(t *testing.T) {
	r := loadReadme(t)
	flat := r.section(t, "Limits").flat()
	for _, w := range []string{"not a goal", "demo interface", "100 committed heights", "409", "data directory", "fsync", "3f+1", "Windows", "gossip", "inbound connections"} {
		if !rdContains(flat, w) {
			t.Errorf("README section \"Limits\": the text %q is missing", w)
		}
	}
	if !rdContains(flat, "127.0.0.1") && !rdContains(flat, "local host") {
		t.Error("README section \"Limits\": neither \"127.0.0.1\" nor \"local host\" is in the text")
	}

	out := r.section(t, "Out of scope")
	items := 0
	for _, l := range out.lines {
		if !l.fence && !l.fenced && rdListItemRe.MatchString(l.text) {
			items++
		}
	}
	if items != 7 {
		t.Errorf("README section \"Out of scope\": it has %d list items, want 7", items)
	}
	for _, w := range []string{"slashing", "validator set", "state sync", "BLS", "smart contract", "DoS", "production"} {
		if !rdContains(out.flat(), w) {
			t.Errorf("README section \"Out of scope\": the text %q is missing", w)
		}
	}
}

var rdFigureRe = regexp.MustCompile(`(?i)[0-9][0-9.,]*\s*(tx/s|tps|transactions per second|transactions/s|ms)\b`)

func TestReadme_NoPerformanceFigure(t *testing.T) {
	r := loadReadme(t)
	found := false
	for _, l := range r.lines {
		if m := rdFigureRe.FindString(l.text); m != "" {
			found = true
			t.Errorf("README line %d: a performance figure %q (performance is not a goal; the README gives no figure)", l.no, m)
		}
	}
	// A number at the end of a line with its unit at the start of the next line.
	flat := strings.Join(strings.Fields(r.text), " ")
	if m := rdFigureRe.FindString(flat); m != "" && !found {
		t.Errorf("README: a performance figure %q across a line break", m)
	}
}

// ---- AC-07 ---------------------------------------------------------------------

var (
	rdBannedRe = regexp.MustCompile(`(?i)\b(teaching|training|study\s+project|educational)\b`)
	rdCIRe     = regexp.MustCompile(`\bCI\b`)
)

func TestReadme_PublicText(t *testing.T) {
	r := loadReadme(t)
	if m := rdBannedRe.FindString(r.text); m != "" {
		t.Errorf("README: the word %q, which a public document of this project must not have", m)
	}
	for _, l := range r.lines {
		for _, c := range l.text {
			if unicode.Is(unicode.Cyrillic, c) {
				t.Errorf("README line %d: a Cyrillic letter (the README is English and has no text of the TZ)", l.no)
				break
			}
		}
		if h := hexRe.FindString(l.text); h != "" {
			t.Errorf("README line %d: a hex string of %d characters (no key, seed or hash)", l.no, len(h))
		}
		if strings.HasPrefix(l.text, "-----BEGIN") {
			t.Errorf("README line %d: a line that starts with -----BEGIN (a key)", l.no)
		}
		if strings.Contains(l.text, "![") || strings.Contains(strings.ToLower(l.text), "<img") {
			t.Errorf("README line %d: an image (![ ... or <img) or a badge", l.no)
		}
		if rdCIRe.MatchString(l.text) {
			t.Errorf("README line %d: the word CI", l.no)
		}
		for _, p := range []string{"/Users/", "/home/", `C:\`} {
			if strings.Contains(l.text, p) {
				t.Errorf("README line %d: the local absolute path %q", l.no, p)
			}
		}
	}
	if !strings.Contains(r.text, "Apache-2.0") {
		t.Error("README: the license name Apache-2.0 is missing")
	}
	license := false
	for _, ln := range linksOf(r.lines) {
		if rdLinkPath(ln.target) == "LICENSE" {
			license = true
		}
	}
	if !license {
		t.Error("README: no link to LICENSE")
	}
}

func TestReadme_Links(t *testing.T) {
	r := loadReadme(t)
	anchors := map[string]bool{}
	for _, h := range r.headings {
		anchors[rdAnchor(h)] = true
	}
	for _, ln := range linksOf(r.lines) {
		target := ln.target
		switch {
		case rdIsURL(target):
			continue
		case strings.HasPrefix(target, "#"):
			if !anchors[strings.ToLower(strings.TrimPrefix(target, "#"))] {
				t.Errorf("README line %d: the link %q names no heading of the README", ln.no, target)
			}
			continue
		}
		p := rdLinkPath(target)
		rel := strings.TrimPrefix(path.Clean(p), "/")
		switch {
		case p == "":
			t.Errorf("README line %d: the link %q has no path", ln.no, target)
		case rel == ".." || strings.HasPrefix(rel, "../"):
			t.Errorf("README line %d: the link %q leaves the repository", ln.no, target)
		default:
			if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(rel))); err != nil {
				t.Errorf("README line %d: the link %q does not resolve to a file or a directory of the repository", ln.no, target)
			} else if pat, ig := rdIgnored(t, rel); ig {
				t.Errorf("README line %d: the link %q is an ignored path (.gitignore pattern %q): Git does not track it", ln.no, target, pat)
			}
		}
	}
}
