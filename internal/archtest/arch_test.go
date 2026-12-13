// Package archtest holds the architecture test: the ADR-0002 ban list and the
// ADR-0003 import directions, checked with go/parser over the source tree.
//
// Scope: the rules apply to non-test files. A test file can use goroutines or
// time to drive a package, and it is not part of the node binary. Packages
// that do not exist yet are skipped, so the test passes in every slice.
package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modPath = "github.com/adverax/consensus"

// ADR-0002: packages that must stay deterministic. internal/sim/runner is
// exempt (one goroutine per seed).
var deterministic = []string{
	"internal/consensus", "internal/node", "internal/app", "internal/chain",
	"internal/evidence", "internal/mempool", "internal/wal", "internal/sim",
	"internal/byzantine", // the actors run in the sim path (byzantine-nodes A-06)
}

const simRunner = "internal/sim/runner"

func isDeterministic(pkg string) bool {
	if pkg == simRunner || strings.HasPrefix(pkg, simRunner+"/") {
		return false
	}
	for _, p := range deterministic {
		if pkg == p || strings.HasPrefix(pkg, p+"/") {
			return true
		}
	}
	return false
}

// goAllowed: `go` statements only in the sim runner and the real-runtime packages.
func goAllowed(pkg string) bool {
	switch pkg {
	case simRunner, "internal/transport", "internal/runtime", "internal/api":
		return true
	}
	return strings.HasPrefix(pkg, "cmd/")
}

var timeBanned = map[string]bool{
	"Now": true, "Since": true, "Until": true, "After": true, "AfterFunc": true,
	"Sleep": true, "NewTimer": true, "NewTicker": true, "Tick": true,
}

// math/rand names that do not use the global source.
var randAllowed = map[string]bool{
	"New": true, "NewSource": true, "NewPCG": true, "NewChaCha8": true, "NewZipf": true,
	"Rand": true, "Source": true, "Source64": true, "PCG": true, "ChaCha8": true, "Zipf": true,
}

// log/slog functions that use the package-level default logger.
var slogDefault = map[string]bool{
	"Debug": true, "Info": true, "Warn": true, "Error": true, "Log": true, "LogAttrs": true,
	"DebugContext": true, "InfoContext": true, "WarnContext": true, "ErrorContext": true,
	"Default": true, "SetDefault": true, "With": true,
}

// ADR-0003: allowed internal imports of each package. types <- domain <- node
// <- runtimes and cmd. internal/byzantine is imported only by internal/sim and
// cmd/byznode (T-27).
var (
	domainPkgs = []string{"internal/consensus", "internal/chain", "internal/app", "internal/mempool", "internal/evidence", "internal/wal"}
	allowed    = buildAllowed()
)

func buildAllowed() map[string][]string {
	withDomain := func(extra ...string) []string {
		return append(append([]string{"internal/types"}, domainPkgs...), extra...)
	}
	m := map[string][]string{
		"internal/types":      {},
		"internal/node":       withDomain(),
		"internal/transport":  withDomain("internal/node"),
		"internal/api":        withDomain("internal/node"),
		"internal/runtime":    withDomain("internal/node", "internal/transport", "internal/api"),
		"internal/byzantine":  withDomain("internal/node"),
		"internal/sim":        withDomain("internal/node", "internal/byzantine"),
		"internal/sim/runner": {"internal/types", "internal/sim"},
	}
	for _, p := range domainPkgs {
		m[p] = withDomain()
	}
	return m
}

func importAllowed(pkg, imp string) (ok bool, why string) {
	if imp == "internal/byzantine" {
		if pkg == "internal/sim" || pkg == "cmd/byznode" {
			return true, ""
		}
		return false, "internal/byzantine is imported only by internal/sim and cmd/byznode (ADR-0003, T-27)"
	}
	if strings.HasPrefix(pkg, "cmd/") {
		return true, "" // cmd packages sit at the top of the layering
	}
	list, known := allowed[pkg]
	if !known {
		return false, "package is not in the ADR-0003 layout"
	}
	for _, a := range list {
		if a == imp {
			return true, ""
		}
	}
	return false, "import direction violates ADR-0003 (types <- domain <- node <- runtimes and cmd)"
}

// checkFile returns the findings for one non-test file of package pkg
// (a path relative to the module root, for example "internal/consensus").
func checkFile(pkg string, fset *token.FileSet, f *ast.File) []string {
	var out []string
	report := func(p token.Pos, msg string) {
		out = append(out, fset.Position(p).String()+": "+msg)
	}
	det := isDeterministic(pkg)
	names := map[string]string{} // local name -> import path
	for _, spec := range f.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			report(spec.Pos(), "bad import path")
			continue
		}
		name := path.Base(p)
		if p == "math/rand/v2" {
			name = "rand"
		}
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name == "." && (det || p == "time") {
			report(spec.Pos(), "dot import of "+p+" hides banned functions")
		}
		names[name] = p
		if det && p == "crypto/rand" {
			report(spec.Pos(), "crypto/rand is banned in "+pkg+" (ADR-0002)")
		}
		if rel, ok := strings.CutPrefix(p, modPath+"/"); ok {
			if good, why := importAllowed(pkg, rel); !good {
				report(spec.Pos(), "import of "+rel+": "+why)
			}
		}
	}

	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GoStmt:
			if !goAllowed(pkg) {
				report(n.Pos(), "go statement outside sim/runner and the real-runtime packages (ADR-0002)")
			}
		case *ast.SelectorExpr:
			id, ok := n.X.(*ast.Ident)
			if !ok || id.Obj != nil || !det { // Obj != nil: a local name shadows the import
				return true
			}
			sel := n.Sel.Name
			switch names[id.Name] {
			case "time":
				if timeBanned[sel] {
					report(n.Pos(), "time."+sel+" is banned in "+pkg+" (ADR-0002)")
				}
			case "crypto/ed25519":
				if sel == "GenerateKey" {
					report(n.Pos(), "ed25519.GenerateKey is banned in "+pkg+" (ADR-0002)")
				}
			case "math/rand", "math/rand/v2":
				if !randAllowed[sel] {
					report(n.Pos(), "global math/rand source ("+sel+") is banned in "+pkg+" (ADR-0002)")
				}
			case "log/slog":
				if slogDefault[sel] {
					report(n.Pos(), "slog."+sel+" uses the package-level default logger (ADR-0002)")
				}
			}
		}
		return true
	})

	if det {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, s := range gd.Specs {
				if vs := s.(*ast.ValueSpec); !varAllowed(vs, names) {
					report(vs.Pos(), "package-level var is not an error value or a table (ADR-0002)")
				}
			}
		}
	}
	return out
}

// varAllowed: a package-level var may be blank (compile-time assertion), an
// error value (errors.New, fmt.Errorf, or declared with type error), or a table
// (a composite literal). Read-only use of a table is not provable here; review
// covers it.
func varAllowed(vs *ast.ValueSpec, names map[string]string) bool {
	blank := true
	for _, n := range vs.Names {
		blank = blank && n.Name == "_"
	}
	if blank {
		return true
	}
	if len(vs.Values) == 0 {
		id, ok := vs.Type.(*ast.Ident)
		return ok && id.Name == "error"
	}
	for _, v := range vs.Values {
		switch v := v.(type) {
		case *ast.CompositeLit:
		case *ast.UnaryExpr:
			if _, ok := v.X.(*ast.CompositeLit); !ok || v.Op != token.AND {
				return false
			}
		case *ast.CallExpr:
			sel, ok := v.Fun.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Obj != nil {
				return false
			}
			p := names[id.Name]
			if !(p == "errors" && sel.Sel.Name == "New") && !(p == "fmt" && sel.Sel.Name == "Errorf") {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func moduleRoot(t testing.TB) string {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root not found: %v", err)
	}
	return root
}

func TestArchitecture(t *testing.T) {
	root := moduleRoot(t)
	fset := token.NewFileSet()
	var findings []string
	scanned := 0
	for _, top := range []string{"internal", "cmd"} {
		start := filepath.Join(root, top)
		if _, err := os.Stat(start); err != nil {
			continue
		}
		err := filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "testdata" {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(root, filepath.Dir(p))
			if err != nil {
				return err
			}
			f, err := parser.ParseFile(fset, p, nil, 0)
			if err != nil {
				return err
			}
			scanned++
			findings = append(findings, checkFile(filepath.ToSlash(rel), fset, f)...)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(findings)
	for _, f := range findings {
		t.Error(f)
	}
	t.Logf("scanned %d non-test files", scanned)
}

// T-27: the honest node binary does not contain the attack modes.
func TestNodeBinaryHasNoByzantine(t *testing.T) {
	root := moduleRoot(t)
	if _, err := os.Stat(filepath.Join(root, "cmd", "node")); err != nil {
		t.Skip("cmd/node does not exist yet (slice S3 adds it); the rule runs from then on")
	}
	cmd := exec.Command("go", "list", "-deps", "./cmd/node")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps ./cmd/node: %v", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "internal/byzantine") || strings.HasSuffix(line, "internal/sim") || strings.Contains(line, "internal/sim/") {
			t.Errorf("cmd/node depends on %s", line)
		}
	}
}

// goListDeps returns the import paths that `go list -deps` gives for pkg.
func goListDeps(t *testing.T, pkg string) []string {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", pkg)
	cmd.Dir = moduleRoot(t)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps %s: %v", pkg, err)
	}
	return strings.Fields(string(out))
}

func isPkg(dep, pkg string) bool {
	return strings.HasSuffix(dep, "/"+pkg) || strings.Contains(dep, "/"+pkg+"/")
}

// demo AC-08 (T-27, R-10, C-06): cmd/byznode has the attack actors and not the
// simulator; internal/runtime has no attack code (it only offers a network-wrap
// option); cmd/node has neither.
func TestByznodeAndRuntimeDeps(t *testing.T) {
	for _, c := range []struct {
		pkg                string
		wantByz, forbidByz bool
		forbidSim          bool
	}{
		{pkg: "./cmd/byznode", wantByz: true, forbidSim: true},
		{pkg: "./internal/runtime", forbidByz: true},
		{pkg: "./cmd/node", forbidByz: true, forbidSim: true},
		{pkg: "./cmd/consensusctl", forbidByz: true, forbidSim: true}, // the honest image holds consensusctl (T-27)
	} {
		hasByz, hasSim := false, false
		for _, d := range goListDeps(t, c.pkg) {
			hasByz = hasByz || isPkg(d, "internal/byzantine")
			hasSim = hasSim || isPkg(d, "internal/sim")
		}
		if c.wantByz && !hasByz {
			t.Errorf("%s does not depend on internal/byzantine", c.pkg)
		}
		if c.forbidByz && hasByz {
			t.Errorf("%s depends on internal/byzantine (T-27)", c.pkg)
		}
		if c.forbidSim && hasSim {
			t.Errorf("%s depends on internal/sim (T-27)", c.pkg)
		}
	}
}

// The checker itself: each rule must fire on a violation and stay quiet on
// permitted code. Without this the test is vacuous while the packages are missing.
func TestCheckerRules(t *testing.T) {
	cases := []struct {
		name string
		pkg  string
		src  string
		want string // substring of a finding; "" means no finding
	}{
		{"time.Now in core", "internal/consensus", `package p; import "time"; func f() { _ = time.Now() }`, "time.Now"},
		{"time.Now as value", "internal/node", `package p; import "time"; var _ = 0; func f() { g := time.Now; _ = g }`, "time.Now"},
		{"time.Sleep renamed import", "internal/chain", `package p; import t "time"; func f() { t.Sleep(1) }`, "time.Sleep"},
		{"time.After", "internal/sim", `package p; import "time"; func f() { <-time.After(1) }`, "time.After"},
		{"time.NewTicker", "internal/wal", `package p; import "time"; func f() { time.NewTicker(1) }`, "time.NewTicker"},
		{"time.Duration is fine", "internal/consensus", `package p; import "time"; func f(d time.Duration) time.Duration { return d * time.Second }`, ""},
		{"local name shadows time", "internal/consensus", `package p; import "time"; var _ time.Duration; func f() { time := struct{ Now int }{}; _ = time.Now }`, ""},
		{"time.Now in internal/byzantine", "internal/byzantine", `package p; import "time"; func f() { _ = time.Now() }`, "time.Now"},
		{"go statement in internal/byzantine", "internal/byzantine", `package p; func f() { go func() {}() }`, "go statement"},
		{"time.Now in runner", "internal/sim/runner", `package p; import "time"; func f() { _ = time.Now() }`, ""},
		{"time.Now in transport", "internal/transport", `package p; import "time"; func f() { _ = time.Now() }`, ""},
		{"dot import of time", "internal/consensus", `package p; import . "time"; func f() { _ = Now() }`, "dot import"},
		{"go in node", "internal/node", `package p; func f() { go func() {}() }`, "go statement"},
		{"go in types", "internal/types", `package p; func f() { go func() {}() }`, "go statement"},
		{"go in runner", "internal/sim/runner", `package p; func f() { go func() {}() }`, ""},
		{"go in transport", "internal/transport", `package p; func f() { go func() {}() }`, ""},
		{"go in cmd", "cmd/node", `package p; func f() { go func() {}() }`, ""},
		{"crypto/rand import", "internal/consensus", `package p; import "crypto/rand"; var _ = rand.Reader`, "crypto/rand"},
		{"crypto/rand in cmd", "cmd/consensusctl", `package p; import "crypto/rand"; var _ = rand.Reader`, ""},
		{"ed25519.GenerateKey", "internal/evidence", `package p; import "crypto/ed25519"; func f() { ed25519.GenerateKey(nil) }`, "GenerateKey"},
		{"ed25519.NewKeyFromSeed is fine", "internal/evidence", `package p; import "crypto/ed25519"; func f() { ed25519.NewKeyFromSeed(nil) }`, ""},
		{"global math/rand", "internal/mempool", `package p; import "math/rand"; func f() int { return rand.Intn(3) }`, "global math/rand"},
		{"global math/rand/v2", "internal/mempool", `package p; import "math/rand/v2"; func f() int { return rand.IntN(3) }`, "global math/rand"},
		{"seeded math/rand/v2 is fine", "internal/sim", `package p; import "math/rand/v2"; func f() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }`, ""},
		{"slog default logger", "internal/node", `package p; import "log/slog"; func f() { slog.Info("x") }`, "slog.Info"},
		{"slog type and injected logger", "internal/node", `package p; import "log/slog"; func f(l *slog.Logger) { l.Info("x") }`, ""},
		{"package-level var", "internal/consensus", `package p; var counter int`, "package-level var"},
		{"package-level var with value", "internal/consensus", `package p; var m = make(map[int]int)`, "package-level var"},
		{"error var", "internal/consensus", `package p; import "errors"; var ErrX = errors.New("x")`, ""},
		{"wrapped error var", "internal/consensus", `package p; import "fmt"; var ErrX = fmt.Errorf("x")`, ""},
		{"table var", "internal/consensus", `package p; var table = []string{"a"}`, ""},
		{"interface assertion", "internal/consensus", `package p; type T struct{}; var _ interface{} = T{}`, ""},
		{"var in function", "internal/consensus", `package p; func f() { var x int; _ = x }`, ""},
		{"package-level var in cmd", "cmd/node", `package p; var counter int`, ""},
		{"core imports node", "internal/consensus", `package p; import _ "github.com/adverax/consensus/internal/node"`, "import direction"},
		{"core imports types", "internal/consensus", `package p; import _ "github.com/adverax/consensus/internal/types"`, ""},
		{"types imports core", "internal/types", `package p; import _ "github.com/adverax/consensus/internal/consensus"`, "import direction"},
		{"node imports transport", "internal/node", `package p; import _ "github.com/adverax/consensus/internal/transport"`, "import direction"},
		{"runtime imports node", "internal/runtime", `package p; import _ "github.com/adverax/consensus/internal/node"`, ""},
		{"byzantine from transport", "internal/transport", `package p; import _ "github.com/adverax/consensus/internal/byzantine"`, "byzantine"},
		{"byzantine from cmd/node", "cmd/node", `package p; import _ "github.com/adverax/consensus/internal/byzantine"`, "byzantine"},
		{"byzantine from sim", "internal/sim", `package p; import _ "github.com/adverax/consensus/internal/byzantine"`, ""},
		{"byzantine from cmd/byznode", "cmd/byznode", `package p; import _ "github.com/adverax/consensus/internal/byzantine"`, ""},
		{"unknown package", "internal/other", `package p; import _ "github.com/adverax/consensus/internal/types"`, "not in the ADR-0003 layout"},
	}
	for _, c := range cases {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "x.go", c.src, 0)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got := checkFile(c.pkg, fset, f)
		switch {
		case c.want == "" && len(got) > 0:
			t.Errorf("%s: unexpected findings %v", c.name, got)
		case c.want != "" && !strings.Contains(strings.Join(got, "\n"), c.want):
			t.Errorf("%s: want a finding with %q, got %v", c.name, c.want, got)
		}
	}
}
