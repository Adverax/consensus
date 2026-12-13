// Package docs has no code. Its test reads the specification map
// (docs/spec-map.md) and fails when the map is broken: a line of Algorithm 1
// that is in no row or in two rows, a kind or a description that is not valid,
// a reference to a file, an identifier, a package or a test that does not
// exist, a TLA+ link of a wrong form, or a text that must not be in a public
// document. The test uses only the Go standard library, reads only the files
// that the map names, and does not use the network.
package docs

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	mapFile   = "spec-map.md"
	repoRoot  = ".."
	lastLine  = 67 // the last line of Algorithm 1
	mapHeader = "Specification map"
)

// ---- the map as text ---------------------------------------------------------

type mdLine struct {
	no   int
	text string
}

type mdRow struct {
	no    int
	cells []string
}

type mdTable struct {
	header []string
	rows   []mdRow
}

type specMap struct {
	all      []mdLine
	text     string
	sections map[string][]mdLine // "## " heading -> lines up to the next "## " heading
}

func loadMap(t *testing.T) *specMap {
	t.Helper()
	data, err := os.ReadFile(mapFile)
	if err != nil {
		t.Fatalf("the specification map %s cannot be read: %v", mapFile, err)
	}
	m := &specMap{text: string(data), sections: map[string][]mdLine{}}
	cur := ""
	for i, s := range strings.Split(m.text, "\n") {
		l := mdLine{no: i + 1, text: strings.TrimRight(s, "\r")}
		m.all = append(m.all, l)
		if name, ok := strings.CutPrefix(l.text, "## "); ok {
			cur = strings.TrimSpace(name)
			if _, dup := m.sections[cur]; !dup {
				m.sections[cur] = nil
			}
			continue
		}
		if cur != "" {
			m.sections[cur] = append(m.sections[cur], l)
		}
	}
	return m
}

func (m *specMap) section(t *testing.T, name string) []mdLine {
	t.Helper()
	s, ok := m.sections[name]
	if !ok {
		t.Fatalf("the map has no section %q (a line that starts with \"## \")", name)
	}
	return s
}

func tablesOf(lines []mdLine) []mdTable {
	var out []mdTable
	var cur []mdLine
	flush := func() {
		if len(cur) >= 2 {
			var tab mdTable
			for i, l := range cur {
				cells := splitRow(l.text)
				switch {
				case i == 0:
					tab.header = cells
				case isSeparator(cells):
				default:
					tab.rows = append(tab.rows, mdRow{no: l.no, cells: cells})
				}
			}
			out = append(out, tab)
		}
		cur = nil
	}
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l.text), "|") {
			cur = append(cur, l)
			continue
		}
		flush()
	}
	flush()
	return out
}

func splitRow(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	cells := strings.Split(s, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

func isSeparator(cells []string) bool {
	for _, c := range cells {
		if strings.Trim(c, "-: ") != "" {
			return false
		}
	}
	return true
}

func (m *specMap) findTable(t *testing.T, lines []mdLine, header ...string) mdTable {
	t.Helper()
	for _, tab := range tablesOf(lines) {
		if strings.Join(tab.header, "|") == strings.Join(header, "|") {
			return tab
		}
	}
	t.Fatalf("no table with the columns %s", strings.Join(header, ", "))
	return mdTable{}
}

var spanRe = regexp.MustCompile("`([^`]+)`")

func spansOf(cell string) []string {
	var out []string
	for _, m := range spanRe.FindAllStringSubmatch(cell, -1) {
		out = append(out, m[1])
	}
	return out
}

// classify tells what a backtick span is: a code reference (path/file.go:Identifier),
// a test reference (package/path:TestName) or something else.
func classify(span string) string {
	left, right, ok := strings.Cut(span, ":")
	switch {
	case !ok:
		return "other"
	case strings.HasSuffix(left, ".go"):
		return "code"
	case strings.HasPrefix(right, "Test"):
		return "test"
	}
	return "other"
}

// refsOf splits the spans of a cell by kind. It reports each span of a wrong kind.
func refsOf(cell, want string, bad func(string)) []string {
	var out []string
	for _, s := range spansOf(cell) {
		if k := classify(s); k == want {
			out = append(out, s)
		} else {
			bad(fmt.Sprintf("%q is not a %s reference", s, map[string]string{"code": "code (path/file.go:Identifier)", "test": "test (package/path:TestName)"}[want]))
		}
	}
	return out
}

// parseRange reads "a" or "a-b" (a hyphen or an en dash).
func parseRange(s string) (from, to int, err error) {
	s = strings.NewReplacer("–", "-", " ", "").Replace(s)
	a, b, isRange := strings.Cut(s, "-")
	if from, err = strconv.Atoi(a); err != nil {
		return 0, 0, fmt.Errorf("%q is not a line or a range of lines", s)
	}
	if !isRange {
		return from, from, nil
	}
	if to, err = strconv.Atoi(b); err != nil {
		return 0, 0, fmt.Errorf("%q is not a line or a range of lines", s)
	}
	return from, to, nil
}

// checkLineList checks a list "a, b-c, d" of Algorithm 1 lines.
func checkLineList(cell string) error {
	if strings.TrimSpace(cell) == "" {
		return fmt.Errorf("no lines")
	}
	for _, tok := range strings.Split(cell, ",") {
		from, to, err := parseRange(strings.TrimSpace(tok))
		if err != nil {
			return err
		}
		if from < 1 || to > lastLine || from > to {
			return fmt.Errorf("lines %d-%d are outside 1-%d", from, to, lastLine)
		}
	}
	return nil
}

// ---- the Go files that the map names -----------------------------------------

type testFunc struct {
	file     string
	hasBuild bool
}

var (
	declCache = map[string]map[string]bool{}
	testCache = map[string]map[string]testFunc{}
)

// localPath makes sure that a reference path is a repository-relative path in
// the tree of this checkout (not in bin/ or .claude/, which hold other checkouts).
func localPath(p string) error {
	if p == "" || !filepath.IsLocal(filepath.FromSlash(p)) || strings.Contains(p, "\\") {
		return fmt.Errorf("path %q is not a repository-relative path", p)
	}
	for _, skip := range []string{"bin/", ".claude/"} {
		if strings.HasPrefix(p, skip) {
			return fmt.Errorf("path %q is in a directory that holds other checkouts", p)
		}
	}
	return nil
}

func recvName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return recvName(e.X)
	case *ast.ParenExpr:
		return recvName(e.X)
	case *ast.IndexExpr:
		return recvName(e.X)
	case *ast.IndexListExpr:
		return recvName(e.X)
	case *ast.Ident:
		return e.Name
	}
	return ""
}

// declsOf returns the declared names of one Go file: functions, types,
// constants and variables as "Name", methods as "Type.Method", struct fields as
// "Type.Field" and interface methods as "Type.Method".
func declsOf(path string) (map[string]bool, error) {
	if d, ok := declCache[path]; ok {
		return d, nil
	}
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(repoRoot, filepath.FromSlash(path)), nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("file %s cannot be parsed: %v", path, err)
	}
	set := map[string]bool{}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil || len(d.Recv.List) == 0 {
				set[d.Name.Name] = true
			} else {
				set[recvName(d.Recv.List[0].Type)+"."+d.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					set[s.Name.Name] = true
					var fields *ast.FieldList
					switch ty := s.Type.(type) {
					case *ast.StructType:
						fields = ty.Fields
					case *ast.InterfaceType:
						fields = ty.Methods
					}
					if fields != nil {
						for _, fl := range fields.List {
							for _, n := range fl.Names {
								set[s.Name.Name+"."+n.Name] = true
							}
						}
					}
				case *ast.ValueSpec:
					for _, n := range s.Names {
						set[n.Name] = true
					}
				}
			}
		}
	}
	delete(set, "_")
	declCache[path] = set
	return set, nil
}

// checkCodeRef returns the problem of a code reference, or "".
func checkCodeRef(ref string) string {
	path, ident, _ := strings.Cut(ref, ":")
	if err := localPath(path); err != nil {
		return err.Error()
	}
	if strings.HasSuffix(path, "_test.go") {
		return "names a test file; a code reference names product code"
	}
	if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(path))); err != nil {
		return fmt.Sprintf("file %s does not exist", path)
	}
	set, err := declsOf(path)
	if err != nil {
		return err.Error()
	}
	if !set[ident] {
		return fmt.Sprintf("identifier %q is not declared in %s", ident, path)
	}
	return ""
}

var testNameRe = regexp.MustCompile(`^Test\w*$`)

// testsOf returns the top-level test functions of the _test.go files of one
// package directory (only that directory).
func testsOf(pkg string) (map[string]testFunc, error) {
	if c, ok := testCache[pkg]; ok {
		return c, nil
	}
	dir := filepath.Join(repoRoot, filepath.FromSlash(pkg))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("package directory %s does not exist", pkg)
	}
	out := map[string]testFunc{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file := filepath.Join(dir, e.Name())
		src, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution|parser.PackageClauseOnly|parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("file %s/%s cannot be parsed: %v", pkg, e.Name(), err)
		}
		header := string(src[:fset.Position(f.Package).Offset])
		build := false
		for _, l := range strings.Split(header, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "//go:build") || strings.HasPrefix(l, "// +build") {
				build = true
			}
		}
		full, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("file %s/%s cannot be parsed: %v", pkg, e.Name(), err)
		}
		for _, d := range full.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && testNameRe.MatchString(fd.Name.Name) {
				if _, dup := out[fd.Name.Name]; !dup {
					out[fd.Name.Name] = testFunc{file: e.Name(), hasBuild: build}
				}
			}
		}
	}
	testCache[pkg] = out
	return out, nil
}

// checkTestRef returns the problem of a test reference, or "".
func checkTestRef(ref string) string {
	pkg, name, _ := strings.Cut(ref, ":")
	if strings.Contains(name, "/") {
		return "is a sub-test reference; only a top-level test function can be named"
	}
	if !testNameRe.MatchString(name) {
		return fmt.Sprintf("%q is not a test function name", name)
	}
	if err := localPath(pkg); err != nil {
		return err.Error()
	}
	tests, err := testsOf(pkg)
	if err != nil {
		return err.Error()
	}
	tf, ok := tests[name]
	switch {
	case !ok:
		return fmt.Sprintf("no top-level test function %s in a _test.go file of package %s", name, pkg)
	case tf.hasBuild:
		return fmt.Sprintf("test %s is in %s/%s, which has a build constraint (the test does not run in go test ./...)", name, pkg, tf.file)
	}
	return ""
}

// ---- the checks --------------------------------------------------------------

func TestSpecMap_Sources(t *testing.T) {
	m := loadMap(t)
	for _, name := range []string{"Sources", "Line map", "Differences from Algorithm 1", "TLA+ specification"} {
		if _, ok := m.sections[name]; !ok {
			t.Errorf("the map has no section %q", name)
		}
	}
	for _, s := range []string{"The latest gossip on BFT consensus", "Buchman", "Kwon", "Milosevic", "652f82d"} {
		if !strings.Contains(m.text, s) {
			t.Errorf("the map does not name %q (the paper, its authors or the base commit)", s)
		}
	}
	idRe := regexp.MustCompile(`1807\.04938(v\d+)?`)
	ids := idRe.FindAllStringSubmatch(m.text, -1)
	if len(ids) == 0 {
		t.Error("the map does not name the arXiv ID 1807.04938")
	}
	for _, id := range ids {
		if id[1] == "" {
			t.Errorf("the arXiv ID %q has no version (write 1807.04938v<k>)", id[0])
		}
	}
}

func TestSpecMap_LineTable(t *testing.T) {
	m := loadMap(t)
	tab := m.findTable(t, m.section(t, "Line map"), "Lines", "Kind", "Description", "Code", "Tests")
	owners := make([][]string, lastLine+1)
	for _, r := range tab.rows {
		if len(r.cells) != 5 {
			t.Errorf("map line %d: the row has %d cells, want 5", r.no, len(r.cells))
			continue
		}
		label := fmt.Sprintf("line table row %q (map line %d)", r.cells[0], r.no)
		from, to, err := parseRange(r.cells[0])
		if err != nil {
			t.Errorf("%s: %v", label, err)
			continue
		}
		if from < 1 || to > lastLine || from > to {
			t.Errorf("%s: lines %d-%d are outside 1-%d", label, from, to, lastLine)
		}
		for l := max(from, 1); l <= min(to, lastLine); l++ {
			owners[l] = append(owners[l], fmt.Sprintf("%q", r.cells[0]))
		}
		kind := r.cells[1]
		switch kind {
		case "rule", "state", "structure":
		default:
			t.Errorf("%s: unknown kind %q (want rule, state or structure)", label, kind)
		}
		if r.cells[2] == "" {
			t.Errorf("%s: the description is empty", label)
		}
		report := func(msg string) { t.Errorf("%s: %s", label, msg) }
		code := refsOf(r.cells[3], "code", report)
		tests := refsOf(r.cells[4], "test", report)
		// The kind that each line must have.
		for l := max(from, 1); l <= min(to, lastLine); l++ {
			var want []string
			switch {
			case l == 1:
				want = []string{"structure"}
			case l <= 9:
				want = []string{"state"}
			case l == 10:
				want = []string{"rule"}
			default:
				want = []string{"rule", "structure"}
			}
			if kind == "rule" || kind == "state" || kind == "structure" {
				ok := false
				for _, w := range want {
					ok = ok || w == kind
				}
				if !ok {
					t.Errorf("%s: kind %q for line %d, want %s", label, kind, l, strings.Join(want, " or "))
					break
				}
			}
		}
		switch kind {
		case "rule":
			if len(code) == 0 {
				t.Errorf("%s: a rule row has no code reference", label)
			}
			if len(tests) == 0 {
				t.Errorf("%s: a rule row has no test reference", label)
			}
		case "state":
			if len(code) == 0 {
				t.Errorf("%s: a state row has no code reference", label)
			}
		case "structure":
			if !strings.Contains(r.cells[2], "no behavior") {
				t.Errorf("%s: a structure row must say in its description why the line has no behavior (the words \"no behavior\")", label)
			}
		}
	}
	for l := 1; l <= lastLine; l++ {
		switch len(owners[l]) {
		case 0:
			t.Errorf("line %d of Algorithm 1 is in no row of the line table", l)
		case 1:
		default:
			t.Errorf("line %d of Algorithm 1 is in more than one row of the line table: %s", l, strings.Join(owners[l], ", "))
		}
	}
}

func TestSpecMap_ExternalFunctions(t *testing.T) {
	m := loadMap(t)
	tab := m.findTable(t, m.section(t, "Line map"), "Function", "Code", "Algorithm 1 lines")
	seen := map[string]int{}
	for _, r := range tab.rows {
		if len(r.cells) != 3 {
			t.Errorf("map line %d: the row has %d cells, want 3", r.no, len(r.cells))
			continue
		}
		name := strings.Trim(r.cells[0], "` ")
		seen[name]++
		label := fmt.Sprintf("external function row %q (map line %d)", name, r.no)
		code := refsOf(r.cells[1], "code", func(msg string) { t.Errorf("%s: %s", label, msg) })
		if len(code) == 0 {
			t.Errorf("%s: no code reference", label)
		}
		if err := checkLineList(r.cells[2]); err != nil {
			t.Errorf("%s: Algorithm 1 lines: %v", label, err)
		}
	}
	for _, f := range []string{"proposer", "getValue", "valid", "id", "broadcast", "schedule", "timeoutPropose", "timeoutPrevote", "timeoutPrecommit"} {
		switch seen[f] {
		case 0:
			t.Errorf("the external function table has no row for %q", f)
		case 1:
		default:
			t.Errorf("the external function table has %d rows for %q", seen[f], f)
		}
	}
}

// TestSpecMap_References resolves each code reference and each test reference
// in the map. It also prints the command of the pass check of the delivery
// (AC-02 (d)) with go test -v.
func TestSpecMap_References(t *testing.T) {
	m := loadMap(t)
	names := map[string]bool{}
	pkgs := map[string]bool{}
	nCode, nTest := 0, 0
	for _, l := range m.all {
		for _, s := range spansOf(l.text) {
			switch classify(s) {
			case "code":
				nCode++
				if msg := checkCodeRef(s); msg != "" {
					t.Errorf("map line %d: code reference %q: %s", l.no, s, msg)
				}
			case "test":
				nTest++
				if msg := checkTestRef(s); msg != "" {
					t.Errorf("map line %d: test reference %q: %s", l.no, s, msg)
					continue
				}
				pkg, name, _ := strings.Cut(s, ":")
				names[name], pkgs["./"+pkg] = true, true
			}
		}
	}
	if nCode == 0 || nTest == 0 {
		t.Errorf("the map has %d code references and %d test references", nCode, nTest)
	}
	var ns, ps []string
	for n := range names {
		ns = append(ns, n)
	}
	for p := range pkgs {
		ps = append(ps, p)
	}
	sort.Strings(ns)
	sort.Strings(ps)
	t.Logf("%d code references, %d test references, %d different tests", nCode, nTest, len(ns))
	t.Logf("go test -race -json -run '^(%s)$' %s", strings.Join(ns, "|"), strings.Join(ps, " "))
}

type entry struct {
	heading mdLine
	body    []mdLine
}

func (e entry) label(name string) (string, bool) {
	prefix := "- " + name + ":"
	for _, l := range e.body {
		if rest, ok := strings.CutPrefix(l.text, prefix); ok {
			return strings.TrimSpace(rest), true
		}
	}
	return "", false
}

func (e entry) text() string {
	var b strings.Builder
	b.WriteString(e.heading.text + "\n")
	for _, l := range e.body {
		b.WriteString(l.text + "\n")
	}
	return b.String()
}

func TestSpecMap_Differences(t *testing.T) {
	m := loadMap(t)
	sec := m.section(t, "Differences from Algorithm 1")

	// An entry starts at a "#### " heading and ends at the next heading.
	var entries []entry
	open := false
	for _, l := range sec {
		switch {
		case strings.HasPrefix(l.text, "#### "):
			entries = append(entries, entry{heading: l})
			open = true
		case strings.HasPrefix(l.text, "#"):
			open = false
		case open:
			entries[len(entries)-1].body = append(entries[len(entries)-1].body, l)
		}
	}
	find := func(what string, match func(h string) bool) (entry, bool) {
		for _, e := range entries {
			if match(e.heading.text) {
				return e, true
			}
		}
		t.Errorf("the section has no entry for %s (a heading that starts with \"#### \")", what)
		return entry{}, false
	}
	has := func(subs ...string) func(string) bool {
		return func(h string) bool {
			for _, s := range subs {
				if !strings.Contains(h, s) {
					return false
				}
			}
			return true
		}
	}
	type need struct {
		what    string
		match   func(string) bool
		phrases []string // text that the C1 clause gives
		tests   []string // tests that the entry must cite
	}
	const restoreTest = "TestInv7and8_AC11_RestoreSchedulesOneTimeout"
	needs := []need{
		{"C1 inv. 4", has("inv. 4"), []string{"counts all messages", "f+1", "floor((n-1)/(f+1))", "KnownVotes", "F-22", "Q-089", "design-note.md", "section 5"}, nil},
		{"C1 inv. 13", has("inv. 13"), []string{"earlier nil precommit", "safe at any time in Algorithm 1"}, []string{restoreTest}},
		{"C1 inv. 8 at step precommit", has("inv. 8", "precommit"), []string{"safe at any time in Algorithm 1"}, []string{restoreTest}},
		{"C1 inv. 8 at step propose", has("inv. 8", "propose"), []string{"safe at any time in Algorithm 1"}, []string{restoreTest}},
		{"C1 inv. 14", has("inv. 14"), []string{"locks only increase", "depends on the timeouts"}, nil},
		{"one proposal for each round", has("one proposal"), nil, nil},
	}
	for _, n := range needs {
		e, ok := find(n.what, n.match)
		if !ok {
			continue
		}
		label := fmt.Sprintf("difference %q (map line %d)", strings.TrimPrefix(e.heading.text, "#### "), e.heading.no)
		for _, name := range []string{"Lines", "Code", "Safety", "Liveness", "Clause", "Tests"} {
			if v, ok := e.label(name); !ok || v == "" {
				t.Errorf("%s: no item %q (a line \"- %s: ...\")", label, name, name)
			}
		}
		if v, ok := e.label("Tests"); ok {
			hasTest := false
			for _, s := range spansOf(v) {
				hasTest = hasTest || classify(s) == "test"
			}
			if !hasTest && !strings.Contains(v, "no direct test") {
				t.Errorf("%s: the item Tests names no test and does not say \"no direct test\"", label)
			}
			for _, want := range n.tests {
				if !strings.Contains(v, want) {
					t.Errorf("%s: the item Tests does not cite %s", label, want)
				}
			}
		}
		for _, p := range n.phrases {
			if !strings.Contains(e.text(), p) {
				t.Errorf("%s: the text does not have %q", label, p)
			}
		}
	}

	tab := m.findTable(t, sec, "Choice", "Lines", "Behavior", "Source", "Tests")
	for _, key := range []string{"rule order", "proposer", "timeout", "maxround", "round skip", "duplicate", "other heights", "height change", "valid"} {
		found := false
		for _, r := range tab.rows {
			found = found || strings.Contains(strings.ToLower(r.cells[0]), key)
		}
		if !found {
			t.Errorf("the table of implementation choices has no row for %q", key)
		}
	}
	for _, r := range tab.rows {
		if len(r.cells) != 5 {
			t.Errorf("map line %d: the row of the implementation choices has %d cells, want 5", r.no, len(r.cells))
			continue
		}
		for i, name := range []string{"Choice", "Lines", "Behavior", "Source", "Tests"} {
			if r.cells[i] == "" {
				t.Errorf("implementation choice %q (map line %d): the cell %s is empty", r.cells[0], r.no, name)
			}
		}
	}
}

var tlaURL = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/blob/v\d+\.\d+\.\d+/(?:[A-Za-z0-9_.-]+/)*TendermintAcc_004_draft\.tla$`)

func TestSpecMap_TLA(t *testing.T) {
	m := loadMap(t)
	sec := m.section(t, "TLA+ specification")
	var text strings.Builder
	for _, l := range sec {
		text.WriteString(l.text + "\n")
	}
	urlRe := regexp.MustCompile(`https://github\.com/[^\s)>\]` + "`" + `]*`)
	urls := urlRe.FindAllString(text.String(), -1)
	if len(urls) == 0 {
		t.Error("the TLA+ section has no https://github.com/ link")
	}
	for _, u := range urls {
		if !tlaURL.MatchString(u) {
			t.Errorf("TLA+ link %q: want https://github.com/<owner>/<repo>/blob/v<major>.<minor>.<patch>/<path>/TendermintAcc_004_draft.tla (a release tag of digits, the file TendermintAcc_004_draft.tla)", u)
		}
	}
	for _, s := range []string{"CometBFT", "Informal Systems", "no own TLA+ model", "no model check", "without network access", "release gate"} {
		if !strings.Contains(text.String(), s) {
			t.Errorf("the TLA+ section does not have the text %q", s)
		}
	}

	tab := m.findTable(t, sec, "TLA+ name", "Kind", "Go identifier", "Algorithm 1 lines")
	if len(tab.rows) == 0 {
		t.Error("the TLA+ name map has no rows")
	}
	seen := map[string]bool{}
	for _, r := range tab.rows {
		if len(r.cells) != 4 {
			t.Errorf("map line %d: the row of the name map has %d cells, want 4", r.no, len(r.cells))
			continue
		}
		name := r.cells[0]
		label := fmt.Sprintf("TLA+ name map row %q (map line %d)", name, r.no)
		if name == "" || seen[name] {
			t.Errorf("%s: the name is empty or appears two times", label)
		}
		seen[name] = true
		if r.cells[1] != "variable" && r.cells[1] != "action" {
			t.Errorf("%s: kind %q (want variable or action)", label, r.cells[1])
		}
		cell := r.cells[2]
		if len(spansOf(cell)) > 0 {
			refsOf(cell, "code", func(msg string) { t.Errorf("%s: %s", label, msg) })
		} else {
			reason, ok := strings.CutPrefix(cell, "no counterpart")
			if !ok || len(strings.Trim(reason, ": .")) < 15 {
				t.Errorf("%s: the Go identifier cell has no code reference and does not say \"no counterpart\" with a reason", label)
			}
			if !strings.EqualFold(r.cells[3], "none") {
				t.Errorf("%s: a row with no counterpart has Algorithm 1 lines %q (want none)", label, r.cells[3])
			}
			continue
		}
		if err := checkLineList(r.cells[3]); err != nil {
			t.Errorf("%s: Algorithm 1 lines: %v", label, err)
		}
	}
}

var (
	wordRe = regexp.MustCompile(`(?i)teaching|training|study project`)
	hexRe  = regexp.MustCompile(`[0-9A-Fa-f]{64,}`)
)

func TestSpecMap_PublicText(t *testing.T) {
	m := loadMap(t)
	if !strings.HasPrefix(m.text, "# "+mapHeader) {
		t.Errorf("the map must start with the title %q", "# "+mapHeader)
	}
	for _, l := range m.all {
		if w := wordRe.FindString(l.text); w != "" {
			t.Errorf("map line %d has the word %q, which a public document of this project must not have", l.no, w)
		}
		if h := hexRe.FindString(l.text); h != "" {
			t.Errorf("map line %d has a hex string of %d characters (a key or a hash must not be in the map)", l.no, len(h))
		}
	}
}
