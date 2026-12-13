package docs

// The checks of docs/cft-vs-bft.md (task design-doc, A-05). They read the
// document, .gitignore and a directory scan of internal/ and cmd/. They use the
// Go standard library, no network and no child process. Each message names the
// section or the defect. The matching rules are the rules of the task goal,
// section "Acceptance criteria": a heading is a "## " line outside a fenced
// block; white space is joined before each match; a required word is matched in
// the section body without letter case, unless the rule says otherwise; a
// banned word is matched as a whole word; a formula string is a token (the
// character before it is not a letter or a digit).

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

const (
	ddFile  = "docs/cft-vs-bft.md"
	ddTitle = "# CFT vs BFT: what changes when nodes cannot be trusted"
	ddWords = 3000
)

// ddSections are the level-2 headings of the interface contract, in order.
var ddSections = []string{
	"Fault model",
	"Quorums",
	"Signed messages",
	"Proposer rotation and locks",
	"Commit certificates and block sync",
	"Equivocation and Evidence",
	"Crash recovery",
	"Testing",
	"Costs and limits",
	"References",
}

// ---- the document as text --------------------------------------------------------

type ddDoc struct {
	text     string
	lines    []rdLine
	intro    []rdLine    // the lines between the title line and the first level-2 heading
	sections []rdSection // level-2 sections, in order of the file
	headings []string    // the text of each heading of any level outside fenced blocks
}

// ddFenceRe is a fence line: 0 to 3 leading spaces, then three or more backticks
// or tildes (CommonMark). A line with 4 or more leading spaces is not a fence.
var ddFenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")

// ddFenceOf returns the fence run of a line and the text after it. A fence of
// backticks has no backtick in the text after it.
func ddFenceOf(s string) (run, rest string, ok bool) {
	m := ddFenceRe.FindStringSubmatch(s)
	if m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`")) {
		return "", "", false
	}
	return m[1], m[2], true
}

// loadDesignDoc reads the document and cuts it into lines and sections. The
// fence rule is ddFenceOf.
func loadDesignDoc(t *testing.T) *ddDoc {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash("docs/cft-vs-bft.md")))
	if err != nil {
		t.Fatalf("the design doc %s cannot be read (it must exist): %v", ddFile, err)
	}
	d := &ddDoc{text: string(data)}
	open := ""
	cur := -1
	for i, s := range strings.Split(d.text, "\n") {
		l := rdLine{no: i + 1, text: strings.TrimRight(s, "\r")}
		run, rest, isFence := ddFenceOf(l.text)
		switch {
		case open == "" && isFence:
			open, l.fence = run, true
		case open != "":
			if isFence && run[0] == open[0] && len(run) >= len(open) && strings.TrimSpace(rest) == "" {
				open, l.fence = "", true
			} else {
				l.fenced = true
			}
		}
		d.lines = append(d.lines, l)
		if !l.fence && !l.fenced {
			if m := rdHeadingRe.FindStringSubmatch(l.text); m != nil {
				d.headings = append(d.headings, m[1])
			}
			if name, ok := strings.CutPrefix(l.text, "## "); ok {
				d.sections = append(d.sections, rdSection{name: strings.TrimSpace(name)})
				cur = len(d.sections) - 1
				continue
			}
		}
		switch {
		case cur >= 0:
			d.sections[cur].lines = append(d.sections[cur].lines, l)
		case i > 0:
			d.intro = append(d.intro, l)
		}
	}
	return d
}

// ddFlat joins each run of white space (line breaks included) to one space.
func ddFlat(s string) string { return strings.Join(strings.Fields(s), " ") }

// find returns the section with the exact name, or false.
func (d *ddDoc) find(name string) (rdSection, bool) {
	for _, s := range d.sections {
		if s.name == name {
			return s, true
		}
	}
	return rdSection{}, false
}

// ---- matching rules ----------------------------------------------------------------

type ddKind int

const (
	ddPlain   ddKind = iota // case-insensitive substring
	ddCase                  // case-sensitive substring
	ddWord                  // case-sensitive whole word
	ddFormula               // case-insensitive token: no letter or digit before it
)

type ddNeed struct {
	s    string
	kind ddKind
}

func ddHas(flat string, n ddNeed) bool {
	switch n.kind {
	case ddCase:
		return strings.Contains(flat, n.s)
	case ddWord:
		return regexp.MustCompile(`(?:^|[^\p{L}])` + regexp.QuoteMeta(n.s) + `(?:[^\p{L}]|$)`).MatchString(flat)
	case ddFormula:
		return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])` + regexp.QuoteMeta(n.s)).MatchString(flat)
	}
	return strings.Contains(strings.ToLower(flat), strings.ToLower(n.s))
}

func ddPlainNeeds(words ...string) []ddNeed {
	var out []ddNeed
	for _, w := range words {
		out = append(out, ddNeed{w, ddPlain})
	}
	return out
}

// ddRequired lists the strings that each section body must have (AC-02).
var ddRequired = map[string][]ddNeed{
	"Fault model": append(ddPlainNeeds("crash", "Byzantine"),
		ddNeed{"3f+1", ddFormula}, ddNeed{"2f+1", ddFormula},
		ddNeed{"GST", ddPlain}, ddNeed{"Agreement", ddPlain}, ddNeed{"Validity", ddPlain},
		ddNeed{"Integrity", ddPlain}, ddNeed{"Liveness", ddPlain}),
	"Quorums": append([]ddNeed{{"2f+1", ddFormula}, {"f+1", ddFormula}},
		ddPlainNeeds("majority", "honest")...),
	"Signed messages": ddPlainNeeds("ed25519", "signature", "validator set", "proposal", "prevote", "precommit"),
	"Proposer rotation and locks": append(ddPlainNeeds("proposer", "leader", "timeout"),
		ddNeed{"lockedValue", ddCase}, ddNeed{"lockedRound", ddCase},
		ddNeed{"validValue", ddCase}, ddNeed{"validRound", ddCase}),
	"Commit certificates and block sync": append([]ddNeed{{"commit certificate", ddPlain}, {"2f+1", ddFormula}},
		ddPlainNeeds("block sync")...),
	"Equivocation and Evidence": append(ddPlainNeeds("equivocation", "consensusctl evidence verify", "slashing"),
		ddNeed{"Evidence", ddWord}),
	"Crash recovery": ddPlainNeeds("WAL", "fsync", "data directory", "restart"),
	"Testing":        ddPlainNeeds("seed", "Byzantine", "Agreement", "1000"),
	"Costs and limits": append([]ddNeed{{"3f+1", ddFormula}, {"2f+1", ddFormula}},
		ddPlainNeeds("not a goal", "gossip", "GST")...),
}

// ddCodeSections must name one or more code paths (AC-03 (a)).
var ddCodeSections = []string{
	"Signed messages",
	"Proposer rotation and locks",
	"Commit certificates and block sync",
	"Equivocation and Evidence",
	"Crash recovery",
	"Testing",
}

// ---- code paths -----------------------------------------------------------------

// ddCodeDirs scans internal/ and cmd/: the directories that have one or more
// .go files, test files included (the key is the slash path from the root).
func ddCodeDirs(t *testing.T) map[string]bool {
	t.Helper()
	set := map[string]bool{}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, top), func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				if e.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(p, ".go") {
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
	return set
}

// ddCodePaths lists the code paths of a text: the path tokens (rdPathTokens)
// that start with internal/ or cmd/.
func ddCodePaths(s string) []string {
	var out []string
	for _, tok := range rdPathTokens(s) {
		if strings.HasPrefix(tok, "internal/") || strings.HasPrefix(tok, "cmd/") {
			out = append(out, tok)
		}
	}
	return out
}

// ddCodePathOK is true for a directory of the scan or an existing .go file in one.
func ddCodePathOK(dirs map[string]bool, p string) bool {
	if dirs[p] {
		return true
	}
	if !strings.HasSuffix(p, ".go") || !dirs[path.Dir(p)] {
		return false
	}
	st, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(p)))
	return err == nil && !st.IsDir()
}

// ---- the tests -------------------------------------------------------------------

// AC-01: title, introduction, headings, bodies.
func TestDesignDoc_Structure(t *testing.T) {
	d := loadDesignDoc(t)
	if first := d.lines[0].text; first != ddTitle {
		t.Errorf("design doc title: the first line is %q, want %q", first, ddTitle)
	}

	intro := ""
	for _, l := range d.intro {
		intro += l.text + "\n"
	}
	if strings.TrimSpace(intro) == "" {
		t.Error("design doc introduction: no text between the title and the first level-2 heading")
	}
	has := map[string]bool{}
	for _, ln := range linksOf(d.intro) {
		has[rdLinkPath(ln.target)] = true
	}
	for _, want := range []string{"../README.md", "spec-map.md"} {
		if !has[want] {
			t.Errorf("design doc introduction: no link to %s", want)
		}
	}

	var got []string
	for _, s := range d.sections {
		got = append(got, s.name)
	}
	count := map[string]int{}
	for _, g := range got {
		count[g]++
	}
	known := map[string]bool{}
	for _, w := range ddSections {
		known[w] = true
		switch count[w] {
		case 1:
		case 0:
			t.Errorf("design doc headings: the level-2 heading %q is missing", w)
		default:
			t.Errorf("design doc headings: the level-2 heading %q is present %d times, want one", w, count[w])
		}
	}
	for _, g := range got {
		if !known[g] {
			t.Errorf("design doc headings: the level-2 heading %q is not one of the ten sections", g)
		}
	}
	// The order: the first occurrences of the known headings must follow ddSections.
	pos := map[string]int{}
	for i, w := range ddSections {
		pos[w] = i
	}
	last, seen := -1, map[string]bool{}
	for _, g := range got {
		i, ok := pos[g]
		if !ok || seen[g] {
			continue
		}
		seen[g] = true
		if i < last {
			t.Errorf("design doc headings: the heading %q is out of order; the order is %q, want %q", g, got, ddSections)
			break
		}
		last = i
	}

	for _, name := range ddSections {
		s, ok := d.find(name)
		if !ok {
			continue
		}
		if strings.TrimSpace(s.flat()) == "" {
			t.Errorf("design doc section %q: the body is empty", name)
		}
	}
}

// AC-02: the required words of each section.
func TestDesignDoc_RequiredWords(t *testing.T) {
	d := loadDesignDoc(t)
	for _, name := range ddSections {
		needs, ok := ddRequired[name]
		if !ok {
			continue
		}
		s, found := d.find(name)
		if !found {
			t.Errorf("design doc section %q: missing, so its required words cannot be found", name)
			continue
		}
		flat := s.flat()
		for _, n := range needs {
			if !ddHas(flat, n) {
				t.Errorf("design doc section %q: the required %s %q is missing", name, ddKindName(n.kind), n.s)
			}
		}
	}
}

func ddKindName(k ddKind) string {
	switch k {
	case ddCase:
		return "string (case-sensitive)"
	case ddWord:
		return "word (case-sensitive, whole word)"
	case ddFormula:
		return "formula token"
	}
	return "string"
}

// AC-03: the code paths.
func TestDesignDoc_CodePaths(t *testing.T) {
	d := loadDesignDoc(t)
	dirs := ddCodeDirs(t)
	for _, name := range ddCodeSections {
		s, ok := d.find(name)
		if !ok {
			t.Errorf("design doc section %q: missing, so its code paths cannot be found", name)
			continue
		}
		if len(ddCodePaths(s.flat())) == 0 {
			t.Errorf("design doc section %q: no code path (internal/<package> or cmd/<command>)", name)
		}
	}
	for _, l := range d.lines {
		for _, p := range ddCodePaths(l.text) {
			if !ddCodePathOK(dirs, p) {
				t.Errorf("design doc line %d: the code path %q is not a directory with Go files of internal/ or cmd/, and not a Go file in one", l.no, p)
			}
		}
	}
}

// AC-04: the references and the URL rule.
func TestDesignDoc_References(t *testing.T) {
	d := loadDesignDoc(t)
	if s, ok := d.find("References"); !ok {
		t.Error(`design doc section "References": missing`)
	} else {
		flat := s.flat()
		for _, want := range []string{"1807.04938", "In Search of an Understandable Consensus Algorithm"} {
			if !strings.Contains(flat, want) {
				t.Errorf("design doc section %q: the reference text %q is missing (case-sensitive)", "References", want)
			}
		}
	}
	for _, l := range d.lines {
		low := strings.ToLower(l.text)
		for _, p := range []string{"http://", "https://", "www."} {
			if strings.Contains(low, p) {
				t.Errorf("design doc line %d: the external URL form %q (the document has no URL)", l.no, p)
			}
		}
	}
}

var (
	ddHexRe  = regexp.MustCompile(`[0-9a-fA-F]{64,}`)
	ddPerfRe = regexp.MustCompile(`(?i)[0-9][0-9.,]*\s*(?:tx/s|tps|transactions per second|transactions/s|ops/s|ms|µs)(?:[^\p{L}]|$)`)
)

// AC-05 (a), (b), (c), (d), (f): the public text rules.
func TestDesignDoc_PublicText(t *testing.T) {
	d := loadDesignDoc(t)
	flat := ddFlat(d.text)
	low := strings.ToLower(flat) // the banned words are lower case; ddWord is case-sensitive
	for _, w := range []string{"teaching", "training", "educational"} {
		if ddHas(low, ddNeed{w, ddWord}) {
			t.Errorf("design doc: the word %q, which a public document of this project must not have", w)
		}
	}
	if ddHas(low, ddNeed{"study project", ddWord}) {
		t.Error(`design doc: the words "study project", which a public document of this project must not have`)
	}
	for _, l := range d.lines {
		for _, c := range l.text {
			if unicode.Is(unicode.Cyrillic, c) {
				t.Errorf("design doc line %d: a Cyrillic letter (the document is English and has no text of the TZ)", l.no)
				break
			}
		}
		if h := ddHexRe.FindString(l.text); h != "" {
			t.Errorf("design doc line %d: a hex string of %d characters (no key, seed or hash)", l.no, len(h))
		}
		if strings.HasPrefix(l.text, "-----BEGIN") {
			t.Errorf("design doc line %d: a line that starts with -----BEGIN (a key)", l.no)
		}
		if strings.Contains(l.text, "![") || strings.Contains(strings.ToLower(l.text), "<img") {
			t.Errorf("design doc line %d: an image (the document has no image)", l.no)
		}
		for _, p := range []string{"/Users/", "/home/", `C:\`} {
			if strings.Contains(l.text, p) {
				t.Errorf("design doc line %d: the local absolute path %q", l.no, p)
			}
		}
	}
	if m := ddPerfRe.FindString(flat); m != "" {
		t.Errorf("design doc: a performance figure or a timeout value %q (NFR-10: the document has no figure)", strings.TrimSpace(m))
	}
}

// AC-05 (e): the links.
func TestDesignDoc_Links(t *testing.T) {
	d := loadDesignDoc(t)
	anchors := map[string]bool{}
	for _, h := range d.headings {
		anchors[rdAnchor(h)] = true
	}
	for _, ln := range linksOf(d.lines) {
		target := ln.target
		switch {
		case rdIsURL(target):
			t.Errorf("design doc line %d: the external link %q (the document has no external link)", ln.no, target)
			continue
		case strings.HasPrefix(target, "#"):
			if !anchors[strings.ToLower(strings.TrimPrefix(target, "#"))] {
				t.Errorf("design doc line %d: the link %q names no heading of the document", ln.no, target)
			}
			continue
		}
		p := rdLinkPath(target)
		if p == "" || strings.HasPrefix(p, "/") {
			t.Errorf("design doc line %d: the link %q is not a relative path", ln.no, target)
			continue
		}
		rel := path.Clean(path.Join("docs", p)) // the document is in docs/
		if rel == ".." || strings.HasPrefix(rel, "../") {
			t.Errorf("design doc line %d: the link %q leaves the repository", ln.no, target)
			continue
		}
		if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(rel))); err != nil {
			t.Errorf("design doc line %d: the link %q (%s) does not resolve to a file or a directory of the repository", ln.no, target, rel)
		} else if pat, ig := rdIgnored(t, rel); ig {
			t.Errorf("design doc line %d: the link %q (%s) is an ignored path (.gitignore pattern %q): Git does not track it", ln.no, target, rel, pat)
		}
	}
}

// AC-05 (g): the length.
func TestDesignDoc_Length(t *testing.T) {
	d := loadDesignDoc(t)
	n := 0
	for _, l := range d.lines {
		if !l.fence && !l.fenced {
			n += len(strings.Fields(l.text))
		}
	}
	if n > ddWords {
		t.Errorf("design doc length: %d words outside fenced blocks, the limit is %d (TZ 9.3: a short document)", n, ddWords)
	}
}
