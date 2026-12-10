package sim

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/wal"
)

func dskMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// dskPut makes a file with content; sync adds the file Sync.
func dskPut(t *testing.T, d *Disk, dir, name, content string, sync bool) {
	t.Helper()
	f, err := d.CreateExcl(dir, name)
	dskMust(t, err)
	_, err = f.Write([]byte(content))
	dskMust(t, err)
	if sync {
		dskMust(t, f.Sync())
	}
	dskMust(t, f.Close())
}

func dskDirSync(t *testing.T, d *Disk, dir string) {
	t.Helper()
	h, err := d.OpenDir(dir)
	dskMust(t, err)
	dskMust(t, h.Sync())
	dskMust(t, h.Close())
}

// dskRead is the current content of a file, or "<absent>".
func dskRead(d *Disk, dir, name string) string {
	if ds := d.dirs[dir]; ds != nil {
		if n := ds.cur[name]; n != nil {
			return string(n.cur)
		}
	}
	return "<absent>"
}

// dskDump is the current state of all directories, in sorted order.
func dskDump(d *Disk) string {
	var b strings.Builder
	for _, dir := range d.sortedDirs() {
		for _, name := range sortedNames(d.dirs[dir].cur) {
			fmt.Fprintf(&b, "%s/%s=%q\n", dir, name, d.dirs[dir].cur[name].cur)
		}
	}
	return b.String()
}

func TestDiskPortSemantics(t *testing.T) {
	d := NewDisk(1)
	dskMust(t, d.Mkdir("d"))
	dskPut(t, d, "d", "a", "hello", true)

	if _, err := d.CreateExcl("d", "a"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("create over existing: %v", err)
	}
	dskPut(t, d, "d", "x.tmp", "t", false)
	if _, err := d.CreateExcl("d", "x.tmp"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("create over existing temp: %v", err)
	}

	f, err := d.OpenWrite("d", "a", false)
	dskMust(t, err)
	_, err = f.Write([]byte("HE"))
	dskMust(t, err)
	if got := dskRead(d, "d", "a"); got != "HEllo" {
		t.Fatalf("open without truncate keeps the trailing bytes: %q", got)
	}
	dskMust(t, f.Close())
	f, err = d.OpenWrite("d", "a", true)
	dskMust(t, err)
	_, err = f.Write([]byte("xy"))
	dskMust(t, err)
	if got, err := d.ReadFile("d", "a"); err != nil || string(got) != "xy" {
		t.Fatalf("open with truncate: %q, %v", got, err)
	}
	dskMust(t, f.Close())
	if f, err := d.OpenWrite("d", "new", false); err != nil || f == nil {
		t.Fatalf("open creates: %v", err)
	}

	dskPut(t, d, "d", "b", "bbb", true)
	dskMust(t, d.Rename("d", "b", "a"))
	if got, _ := d.ReadFile("d", "a"); string(got) != "bbb" {
		t.Fatalf("rename over existing: %q", got)
	}
	names, err := d.ReadDir("d")
	dskMust(t, err)
	if !reflect.DeepEqual(names, []string{"a", "new", "x.tmp"}) {
		t.Fatalf("ReadDir: %v", names)
	}
	dskMust(t, d.Rename("d", "a", "a"))
	if err := d.Rename("d", "zz", "zz"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("rename x to x, absent: %v", err)
	}
	dskMust(t, d.Remove("d", "new"))

	// Absent names and directories, invalid names.
	if err := d.Remove("d", "nope"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("remove absent: %v", err)
	}
	if _, err := d.ReadFile("d", "nope"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("read absent: %v", err)
	}
	if err := d.Rename("d", "nope", "z"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("rename absent: %v", err)
	}
	if _, err := d.ReadDir("nodir"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("readdir absent dir: %v", err)
	}
	if _, err := d.CreateExcl("nodir", "a"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("create in absent dir: %v", err)
	}
	if _, err := d.OpenDir("nodir"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("opendir absent: %v", err)
	}
	for _, bad := range []string{"", ".", "..", "a/b"} {
		if _, err := d.CreateExcl("d", bad); !errors.Is(err, fs.ErrInvalid) {
			t.Fatalf("name %q: %v", bad, err)
		}
	}

	// Closed handles, and handles from before a crash.
	f, err = d.OpenWrite("d", "h", false)
	dskMust(t, err)
	dskMust(t, f.Close())
	if _, err := f.Write([]byte("x")); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("write after close: %v", err)
	}
	if err := f.Sync(); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("sync after close: %v", err)
	}
	if err := f.Close(); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("second close: %v", err)
	}
	h, err := d.OpenDir("d")
	dskMust(t, err)
	dskMust(t, h.Close())
	if err := h.Sync(); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("dir sync after close: %v", err)
	}
	f2, _ := d.OpenWrite("d", "h", false)
	h2, _ := d.OpenDir("d")
	d.ProcessCrash()
	if _, err := f2.Write([]byte("x")); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("file handle from before a crash: %v", err)
	}
	if err := h2.Sync(); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("dir handle from before a crash: %v", err)
	}
	d.PowerLoss(PowerLossPlan{})
	f3, _ := d.OpenWrite("d", "h", false)
	d.PowerLoss(PowerLossPlan{})
	if err := f3.Close(); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("handle from before a power loss: %v", err)
	}
}

// Sequences for the crash tests. durable: all file data has Sync and all
// directory operations have a directory Sync.
var dskSeqs = []struct {
	name    string
	durable bool
	run     func(t *testing.T, d *Disk)
}{
	{"create", true, func(t *testing.T, d *Disk) {
		dskPut(t, d, "d", "a", "one", true)
		dskDirSync(t, d, "d")
	}},
	{"rename-over", true, func(t *testing.T, d *Disk) {
		dskPut(t, d, "d", "a", "old", true)
		dskDirSync(t, d, "d")
		dskPut(t, d, "d", "a.tmp", "new", true)
		dskMust(t, d.Rename("d", "a.tmp", "a"))
		dskDirSync(t, d, "d")
	}},
	{"remove", true, func(t *testing.T, d *Disk) {
		dskPut(t, d, "d", "a", "old", true)
		dskDirSync(t, d, "d")
		dskMust(t, d.Remove("d", "a"))
		dskDirSync(t, d, "d")
	}},
	{"unsynced", false, func(t *testing.T, d *Disk) {
		dskPut(t, d, "d", "a", "one", false)
	}},
}

func TestDiskProcessCrashKeepsCurrentState(t *testing.T) { // AC-09 (a)
	for _, s := range dskSeqs {
		d := NewDisk(3)
		dskMust(t, d.Mkdir("d"))
		s.run(t, d)
		before := dskDump(d)
		d.ProcessCrash()
		if after := dskDump(d); after != before {
			t.Errorf("%s: PC changed the state:\n%s\nafter:\n%s", s.name, before, after)
		}
	}
}

func TestDiskPowerLossAfterDurableSequence(t *testing.T) { // AC-09 (b)
	for _, s := range dskSeqs {
		if !s.durable {
			continue
		}
		for seed := uint64(1); seed <= 10; seed++ {
			d := NewDisk(seed)
			dskMust(t, d.Mkdir("d"))
			s.run(t, d)
			before := dskDump(d)
			d.PowerLoss(PowerLossPlan{})
			if after := dskDump(d); after != before {
				t.Errorf("%s seed %d: PL changed durable state:\n%s\nafter:\n%s", s.name, seed, before, after)
			}
		}
	}
}

// tornDisk has file a with durable content AAAA and unsynced BBBBBBBB appended.
func tornDisk(t *testing.T, seed uint64) *Disk {
	d := NewDisk(seed)
	dskMust(t, d.Mkdir("d"))
	f, err := d.CreateExcl("d", "a")
	dskMust(t, err)
	_, err = f.Write([]byte("AAAA"))
	dskMust(t, err)
	dskMust(t, f.Sync())
	dskDirSync(t, d, "d")
	_, err = f.Write([]byte("BBBBBBBB"))
	dskMust(t, err)
	return d
}

func TestDiskPowerLossTornForms(t *testing.T) { // AC-09 (c)
	forms := map[string]int{}
	for seed := uint64(1); seed <= 60; seed++ {
		d := tornDisk(t, seed)
		if n := d.UnsyncedLen("d", "a"); n != 8 {
			t.Fatalf("unsynced length %d", n)
		}
		d.PowerLoss(PowerLossPlan{})
		got := dskRead(d, "d", "a")
		if len(got) < 4 || len(got) > 12 || got[:4] != "AAAA" {
			t.Fatalf("seed %d: synced bytes or length broken: %q", seed, got)
		}
		tail := got[4:]
		switch {
		case tail == strings.Repeat("B", len(tail)):
			forms["prefix"]++
		case len(tail) == 8 && tail == strings.Repeat("\x00", 8):
			forms["zero"]++
		default:
			forms["garbage"]++
		}
	}
	for _, f := range []string{"prefix", "zero", "garbage"} {
		if forms[f] == 0 {
			t.Errorf("torn form %s never occurred over the seeds: %v", f, forms)
		}
	}

	pin := func(torn Torn) string {
		d := tornDisk(t, 9)
		d.PowerLoss(PowerLossPlan{Torn: torn})
		return dskRead(d, "d", "a")
	}
	if got := pin(Torn{Form: TornPrefix, K: 3}); got != "AAAABBB" {
		t.Errorf("prefix 3: %q", got)
	}
	if got := pin(Torn{Form: TornPrefix, K: 0}); got != "AAAA" {
		t.Errorf("prefix 0: %q", got)
	}
	if got := pin(Torn{Form: TornZero}); got != "AAAA\x00\x00\x00\x00\x00\x00\x00\x00" {
		t.Errorf("zero: %q", got)
	}
	g := pin(Torn{Form: TornGarbage})
	if len(g) != 12 || g[:4] != "AAAA" || strings.Trim(g[4:], "B") == "" || strings.Trim(g[4:], "\x00") == "" {
		t.Errorf("garbage: %q", g)
	}
	// A truncation is not durable until a durable Sync: the synced content returns.
	d := NewDisk(2)
	dskMust(t, d.Mkdir("d"))
	dskPut(t, d, "d", "a", "AAAA", true)
	dskDirSync(t, d, "d")
	_, err := d.OpenWrite("d", "a", true)
	dskMust(t, err)
	d.PowerLoss(PowerLossPlan{})
	if got := dskRead(d, "d", "a"); got != "AAAA" {
		t.Errorf("truncation without Sync survived: %q", got)
	}
}

// dskLabels is the current entries of a directory as name=content.
func dskLabels(d *Disk, dir string) string {
	var out []string
	for _, n := range sortedNames(d.dirs[dir].cur) {
		out = append(out, n+"="+dskRead(d, dir, n))
	}
	return strings.Join(out, ",")
}

// threeOps: x (content "one") is durable. Unsynced: op0 rename x to y, op1
// create x (content "two"), op2 remove y.
func threeOps(t *testing.T, seed uint64) *Disk {
	d := NewDisk(seed)
	dskMust(t, d.Mkdir("d"))
	dskPut(t, d, "d", "x", "one", true)
	dskDirSync(t, d, "d")
	dskMust(t, d.Rename("d", "x", "y"))
	dskPut(t, d, "d", "x", "two", true)
	dskMust(t, d.Remove("d", "y"))
	return d
}

// expectA06 applies the operations of threeOps by the rule A-06, written
// again here with labels in place of inodes.
func expectA06(order []int) string {
	m := map[string]string{"x": "one"}
	for _, i := range order {
		switch i {
		case 0: // link(y, X1), unlink(x) only if x still names X1
			m["y"] = "one"
			if m["x"] == "one" {
				delete(m, "x")
			}
		case 1: // link(x, X2)
			m["x"] = "two"
		case 2: // unlink(y)
			delete(m, "y")
		}
	}
	var out []string
	for _, k := range []string{"x", "y"} {
		if v, ok := m[k]; ok {
			out = append(out, k+"="+v)
		}
	}
	return strings.Join(out, ",")
}

func TestDiskArrangements(t *testing.T) { // AC-09 (d)
	for m, want := range []int{1, 2, 5, 16} {
		d := NewDisk(1)
		dskMust(t, d.Mkdir("d"))
		for i := 0; i < m; i++ {
			dskPut(t, d, "d", fmt.Sprintf("f%d", i), "c", true)
		}
		if got := len(d.Arrangements()); got != want {
			t.Errorf("%d unsynced operations: %d arrangements, want %d", m, got, want)
		}
	}

	base := threeOps(t, 1)
	plans := base.Arrangements()
	if len(plans) != 16 {
		t.Fatalf("%d arrangements", len(plans))
	}
	seen := map[string]bool{}
	for _, p := range plans {
		c := base.Clone()
		c.PowerLoss(p)
		want := expectA06(p.Dirs["d"])
		if got := dskLabels(c, "d"); got != want {
			t.Errorf("plan %v: %q, want %q", p.Dirs["d"], got, want)
		}
		seen[fmt.Sprint(p.Dirs["d"])] = true
	}
	if len(seen) != 16 {
		t.Errorf("%d distinct arrangements", len(seen))
	}

	// Pinned subset and order.
	pin := func(order ...int) string {
		c := base.Clone()
		c.PowerLoss(PowerLossPlan{Dirs: map[string][]int{"d": order}})
		return dskLabels(c, "d")
	}
	if got := pin(1, 0); got != "x=two,y=one" {
		t.Errorf("create then rename: %q", got)
	}
	if got := pin(0, 1); got != "x=two,y=one" {
		t.Errorf("rename then create: %q", got)
	}
	if got := pin(0, 2); got != "" {
		t.Errorf("rename then remove: %q", got)
	}
	if got := pin(); got != "x=one" {
		t.Errorf("no operation: %q", got)
	}

	// A rename never leaves the target absent: both names are never lost.
	r := NewDisk(1)
	dskMust(t, r.Mkdir("d"))
	dskPut(t, r, "d", "f", "old", true)
	dskPut(t, r, "d", "f.tmp", "new", true)
	dskDirSync(t, r, "d")
	dskMust(t, r.Rename("d", "f.tmp", "f"))
	for _, p := range r.Arrangements() {
		c := r.Clone()
		c.PowerLoss(p)
		if got := dskRead(c, "d", "f"); got != "old" && got != "new" {
			t.Errorf("plan %v: target %q", p.Dirs, got)
		}
	}
}

func TestDiskDeterministic(t *testing.T) { // AC-09 (e)
	run := func() string {
		d := tornDisk(t, 77)
		dskPut(t, d, "d", "b", "unsynced", false)
		dskPut(t, d, "d", "c", "unsynced2", false)
		d.PowerLoss(PowerLossPlan{})
		return dskDump(d)
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("same seed, different state:\n%s\n%s", a, b)
	}
	// Different seeds can differ (the model is not constant).
	diff := false
	first := ""
	for seed := uint64(1); seed <= 20; seed++ {
		d := tornDisk(t, seed)
		d.PowerLoss(PowerLossPlan{})
		if first == "" {
			first = dskDump(d)
		} else if dskDump(d) != first {
			diff = true
		}
	}
	if !diff {
		t.Error("all seeds gave the same power loss state")
	}
}

func TestDiskDirectoriesAreSeparate(t *testing.T) { // AC-09 (f)
	build := func(seed uint64) *Disk {
		d := NewDisk(seed)
		dskMust(t, d.Mkdir("A"))
		dskMust(t, d.Mkdir("B"))
		dskPut(t, d, "A", "a", "1", true)
		dskPut(t, d, "B", "b", "2", true)
		dskDirSync(t, d, "A")
		return d
	}
	d := build(1)
	if n := len(d.Arrangements()); n != 2 {
		t.Fatalf("only B has an unsynced operation: %d arrangements", n)
	}
	lost, kept := 0, 0
	for _, p := range d.Arrangements() {
		c := d.Clone()
		c.PowerLoss(p)
		if dskRead(c, "A", "a") != "1" {
			t.Errorf("operation of A lost after its directory Sync")
		}
		if dskRead(c, "B", "b") == "<absent>" {
			lost++
		} else {
			kept++
		}
	}
	if lost == 0 || kept == 0 {
		t.Errorf("B must have lost and kept states: lost %d kept %d", lost, kept)
	}
	for seed := uint64(1); seed <= 20; seed++ {
		c := build(seed)
		c.PowerLoss(PowerLossPlan{})
		if dskRead(c, "A", "a") != "1" {
			t.Fatalf("seed %d: operation of A lost", seed)
		}
	}
}

func TestDiskFsyncErrorMode(t *testing.T) { // AC-10
	run := func(inject bool) string {
		d := NewDisk(5)
		dskMust(t, d.Mkdir("d"))
		f, err := d.CreateExcl("d", "f")
		dskMust(t, err)
		_, err = f.Write([]byte("EEEE"))
		dskMust(t, err)
		dskMust(t, f.Sync())
		dskDirSync(t, d, "d")
		_, err = f.Write([]byte("DDDD"))
		dskMust(t, err)
		if inject {
			d.Inject(Fault{Op: OpSync, Path: "d/f", Mode: SyncLost})
			if err := f.Sync(); !errors.Is(err, ErrInjected) {
				t.Fatalf("first Sync: %v", err)
			}
		}
		if err := f.Sync(); err != nil {
			t.Fatalf("second Sync: %v", err)
		}
		d.PowerLoss(PowerLossPlan{Torn: Torn{Form: TornZero}})
		return dskRead(d, "d", "f")
	}
	if got := run(true); got != "EEEE\x00\x00\x00\x00" {
		t.Errorf("fsync error: %q", got)
	}
	if got := run(false); got != "EEEEDDDD" {
		t.Errorf("control: %q", got)
	}
}

// opCase runs one operation on a disk prepared by prep and gives the state to check.
type opCase struct {
	op   Op
	path string
	prep func(t *testing.T, d *Disk)
	call func(t *testing.T, d *Disk) error
	// after checks the state; effect tells which mode ran.
	after func(t *testing.T, d *Disk, effect bool)
}

func dskBase(t *testing.T, d *Disk) {
	dskMust(t, d.Mkdir("d"))
	dskPut(t, d, "d", "a", "old", true)
	dskPut(t, d, "d", "b", "bee", true)
	dskDirSync(t, d, "d")
}

var dskClosed *fileHandle // the handle of the OpClose case

func TestDiskFaultInjection(t *testing.T) { // AC-11
	var open = func(t *testing.T, d *Disk) *fileHandle {
		f, err := d.OpenWrite("d", "a", false)
		dskMust(t, err)
		return f.(*fileHandle)
	}
	cases := []opCase{
		{OpCreateExcl, "d/n", dskBase,
			func(t *testing.T, d *Disk) error { _, err := d.CreateExcl("d", "n"); return err },
			func(t *testing.T, d *Disk, e bool) {
				if got := dskRead(d, "d", "n") != "<absent>"; got != e {
					t.Errorf("created %v, effect %v", got, e)
				}
			}},
		{OpOpenWrite, "d/n", dskBase,
			func(t *testing.T, d *Disk) error { _, err := d.OpenWrite("d", "n", false); return err },
			func(t *testing.T, d *Disk, e bool) {
				if got := dskRead(d, "d", "n") != "<absent>"; got != e {
					t.Errorf("created %v, effect %v", got, e)
				}
			}},
		{OpSync, "d/a", dskBase,
			func(t *testing.T, d *Disk) error {
				f := open(t, d)
				_, err := f.Write([]byte("NEW"))
				dskMust(t, err)
				return f.Sync()
			},
			func(t *testing.T, d *Disk, e bool) {
				d.PowerLoss(PowerLossPlan{Torn: Torn{Form: TornPrefix, K: 0}})
				want := "old"
				if e {
					want = "NEW"
				}
				if got := dskRead(d, "d", "a"); got != want {
					t.Errorf("after power loss %q, want %q", got, want)
				}
			}},
		{OpClose, "d/a", dskBase,
			func(t *testing.T, d *Disk) error {
				dskClosed = open(t, d)
				return dskClosed.Close()
			},
			func(t *testing.T, d *Disk, e bool) {
				_, err := dskClosed.Write([]byte("z"))
				if closed := errors.Is(err, fs.ErrClosed); closed != e {
					t.Errorf("handle closed %v, effect %v", closed, e)
				}
			}},
		{OpRename, "d/a", dskBase,
			func(t *testing.T, d *Disk) error { return d.Rename("d", "a", "c") },
			func(t *testing.T, d *Disk, e bool) {
				if got := dskRead(d, "d", "c") != "<absent>"; got != e {
					t.Errorf("renamed %v, effect %v", got, e)
				}
			}},
		{OpRemove, "d/a", dskBase,
			func(t *testing.T, d *Disk) error { return d.Remove("d", "a") },
			func(t *testing.T, d *Disk, e bool) {
				if got := dskRead(d, "d", "a") == "<absent>"; got != e {
					t.Errorf("removed %v, effect %v", got, e)
				}
			}},
		{OpReadFile, "d/a", dskBase,
			func(t *testing.T, d *Disk) error { _, err := d.ReadFile("d", "a"); return err }, nil},
		{OpReadDir, "d", dskBase,
			func(t *testing.T, d *Disk) error { _, err := d.ReadDir("d"); return err }, nil},
		{OpOpenDir, "d", dskBase,
			func(t *testing.T, d *Disk) error { _, err := d.OpenDir("d"); return err }, nil},
		{OpDirSync, "d", func(t *testing.T, d *Disk) {
			dskBase(t, d)
			dskPut(t, d, "d", "n", "x", true)
		},
			func(t *testing.T, d *Disk) error {
				h, err := d.OpenDir("d")
				dskMust(t, err)
				return h.Sync()
			},
			func(t *testing.T, d *Disk, e bool) {
				d.PowerLoss(PowerLossPlan{Dirs: map[string][]int{"d": {}}})
				if got := dskRead(d, "d", "n") != "<absent>"; got != e {
					t.Errorf("entry durable %v, effect %v", got, e)
				}
			}},
		{OpDirClose, "d", dskBase,
			func(t *testing.T, d *Disk) error {
				h, err := d.OpenDir("d")
				dskMust(t, err)
				return h.Close()
			}, nil},
	}
	for _, c := range cases { // the write is in TestDiskFaultInjectionWrite
		for _, effect := range []bool{false, true} {
			mode := NoEffect
			if effect {
				mode = EffectOccurred
			}
			// Select by operation kind and name.
			d := NewDisk(1)
			c.prep(t, d)
			d.Inject(Fault{Op: c.op, Path: c.path, Mode: mode})
			if err := c.call(t, d); !errors.Is(err, ErrInjected) {
				t.Errorf("%d by name, effect %v: %v", c.op, effect, err)
			}
			if c.after != nil {
				c.after(t, d, effect)
			}
			// Select by operation number: the last call of the case.
			d = NewDisk(1)
			c.prep(t, d)
			n := len(d.log)
			probe := d.Clone()
			_ = c.call(t, probe)
			last := len(probe.log)
			d.Inject(Fault{N: last, Op: c.op, Mode: mode})
			if err := c.call(t, d); !errors.Is(err, ErrInjected) {
				t.Errorf("%d by number %d, effect %v: %v", c.op, last, effect, err)
			}
			failed := 0
			for _, r := range d.log[n:] {
				if r.Failed {
					failed++
				}
			}
			if failed != 1 || !d.log[last-1].Failed {
				t.Errorf("%d: %d failed calls, last failed %v", c.op, failed, d.log[last-1].Failed)
			}
			if c.after != nil {
				c.after(t, d, effect)
			}
		}
	}
}

func TestDiskFaultInjectionWrite(t *testing.T) { // AC-11, write
	for _, effect := range []bool{false, true} {
		d := NewDisk(1)
		dskBase(t, d)
		f, err := d.OpenWrite("d", "a", true)
		dskMust(t, err)
		mode := NoEffect
		if effect {
			mode = EffectOccurred
		}
		d.Inject(Fault{Op: OpWrite, Path: "d/a", Mode: mode, Prefix: 3})
		n, err := f.Write([]byte("abcdef"))
		if !errors.Is(err, ErrInjected) {
			t.Fatalf("write: %v", err)
		}
		want, wn := "", 0
		if effect {
			want, wn = "abc", 3
		}
		if n != wn || dskRead(d, "d", "a") != want {
			t.Errorf("effect %v: n %d, content %q", effect, n, dskRead(d, "d", "a"))
		}
		if _, err := f.Write([]byte("g")); err != nil {
			t.Errorf("the fault is one shot: %v", err)
		}
	}
}

func TestDiskFaultSelectsOnlyItsCall(t *testing.T) {
	d := NewDisk(1)
	dskBase(t, d)
	d.Inject(Fault{Op: OpRemove, Path: "d/b", Mode: NoEffect})
	if err := d.Remove("d", "a"); err != nil {
		t.Fatalf("other name: %v", err)
	}
	if _, err := d.ReadFile("d", "b"); err != nil {
		t.Fatalf("other op: %v", err)
	}
	if err := d.Remove("d", "b"); !errors.Is(err, ErrInjected) {
		t.Fatalf("selected: %v", err)
	}
	if err := d.Remove("d", "b"); err != nil {
		t.Fatalf("one shot: %v", err)
	}
}

func TestDiskCorruption(t *testing.T) { // AC-11
	setup := func() *Disk {
		d := NewDisk(1)
		dskMust(t, d.Mkdir("d"))
		dskPut(t, d, "d", "a", "hello world", true)
		dskPut(t, d, "d", "mid", "block", true)
		dskDirSync(t, d, "d")
		return d
	}
	states := func(d *Disk) map[string]*Disk {
		pc, pl := d.Clone(), d.Clone()
		pc.ProcessCrash()
		pl.PowerLoss(PowerLossPlan{})
		return map[string]*Disk{"now": d, "PC": pc, "PL": pl}
	}
	d := setup()
	dskMust(t, d.FlipBit("d", "a", 0, 0))
	for k, s := range states(d) {
		if got := dskRead(s, "d", "a"); got != "iello world" {
			t.Errorf("%s flip: %q", k, got)
		}
	}
	d = setup()
	dskMust(t, d.Cut("d", "a", 5))
	for k, s := range states(d) {
		if got := dskRead(s, "d", "a"); got != "hello" {
			t.Errorf("%s cut: %q", k, got)
		}
	}
	d = setup()
	dskMust(t, d.Delete("d", "mid"))
	for k, s := range states(d) {
		if got := dskRead(s, "d", "mid"); got != "<absent>" {
			t.Errorf("%s delete: %q", k, got)
		}
	}
	if err := d.FlipBit("d", "mid", 0, 0); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("flip of a deleted file: %v", err)
	}
	// Corruption is not a port call.
	if len(setup().Log()) == 0 || len(d.Log()) != len(setup().Log()) {
		t.Errorf("corruption calls are logged")
	}
}

func TestDiskCloneIsDeep(t *testing.T) {
	d := tornDisk(t, 4)
	c := d.Clone()
	d.PowerLoss(PowerLossPlan{})
	c.PowerLoss(PowerLossPlan{})
	if dskDump(c) != dskDump(d) {
		t.Fatal("a clone gives the same power loss as the original")
	}
	dskMust(t, d.Remove("d", "a"))
	if dskRead(c, "d", "a") == "<absent>" {
		t.Fatal("clone shares state")
	}
	logs := d.Log()
	logs[0].Failed = true
	if d.Log()[0].Failed {
		t.Fatal("Log returns the internal slice")
	}
}

func TestDiskSortedListing(t *testing.T) {
	d := NewDisk(1)
	dskMust(t, d.Mkdir("d"))
	for _, n := range []string{"b", "c", "a", "B"} {
		dskPut(t, d, "d", n, "x", false)
	}
	got, _ := d.ReadDir("d")
	want := []string{"B", "a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadDir: %v", got)
	}
}

// dskOpenAt opens a file for writing with no truncation; the position is 0.
func dskOpenAt(t *testing.T, d *Disk, dir, name string) wal.File {
	t.Helper()
	f, err := d.OpenWrite(dir, name, false)
	dskMust(t, err)
	return f
}

// SF-R2-01: the torn part covers only the bytes that were written since the
// last Sync, not the synced bytes between them.
func TestDiskTornPartIsTheWrittenBytes(t *testing.T) { // AC-09 (c)
	build := func() *Disk {
		d := NewDisk(3)
		dskMust(t, d.Mkdir("d"))
		f, err := d.CreateExcl("d", "f")
		dskMust(t, err)
		_, err = f.Write([]byte("AAAAAAAAAA"))
		dskMust(t, err)
		dskMust(t, f.Sync())
		dskDirSync(t, d, "d")
		_, err = f.Write([]byte("BBBB")) // bytes 10..13
		dskMust(t, err)
		g := dskOpenAt(t, d, "d", "f")
		_, err = g.Write([]byte("XY")) // bytes 0..1; bytes 2..9 stay synced
		dskMust(t, err)
		if n := d.UnsyncedLen("d", "f"); n != 6 {
			t.Fatalf("unsynced length %d, want 6", n)
		}
		return d
	}
	pin := func(torn Torn) string {
		d := build()
		d.PowerLoss(PowerLossPlan{Torn: torn})
		return dskRead(d, "d", "f")
	}
	if got := pin(Torn{Form: TornZero}); got != "\x00\x00AAAAAAAA\x00\x00\x00\x00" {
		t.Errorf("zero: %q", got)
	}
	if got := pin(Torn{Form: TornPrefix, K: 3}); got != "XYAAAAAAAAB" {
		t.Errorf("prefix 3: %q", got)
	}
	if got := pin(Torn{Form: TornPrefix, K: 0}); got != "AAAAAAAAAA" {
		t.Errorf("prefix 0: %q", got)
	}
	if got := pin(Torn{Form: TornGarbage}); len(got) != 14 || got[2:10] != "AAAAAAAA" {
		t.Errorf("garbage: %q", got)
	}
	for seed := uint64(1); seed <= 40; seed++ {
		d := build()
		d.rng = rand.New(rand.NewPCG(seed, 1))
		d.PowerLoss(PowerLossPlan{})
		if got := dskRead(d, "d", "f"); len(got) < 10 || got[2:10] != "AAAAAAAA" {
			t.Fatalf("seed %d: synced bytes outside the written bytes changed: %q", seed, got)
		}
	}
}

// SF-R2-02: data written after a failed Sync follows the normal rule, and a
// rewrite of the bytes of the failed Sync followed by a good Sync is durable.
func TestDiskFsyncErrorThenRewrite(t *testing.T) { // AC-10
	build := func() (*Disk, wal.File) {
		d := NewDisk(5)
		dskMust(t, d.Mkdir("d"))
		f, err := d.CreateExcl("d", "f")
		dskMust(t, err)
		_, err = f.Write([]byte("EEEE"))
		dskMust(t, err)
		dskMust(t, f.Sync())
		dskDirSync(t, d, "d")
		_, err = f.Write([]byte("DDDD"))
		dskMust(t, err)
		d.Inject(Fault{Op: OpSync, Path: "d/f", Mode: SyncLost})
		if err := f.Sync(); !errors.Is(err, ErrInjected) {
			t.Fatalf("first Sync: %v", err)
		}
		return d, f
	}
	zero := PowerLossPlan{Torn: Torn{Form: TornZero}}

	d, _ := build()
	g := dskOpenAt(t, d, "d", "f")
	_, err := g.Write([]byte("NNNNNNNN"))
	dskMust(t, err)
	dskMust(t, g.Sync())
	d.PowerLoss(zero)
	if got := dskRead(d, "d", "f"); got != "NNNNNNNN" {
		t.Errorf("rewrite and good Sync: %q", got)
	}

	// Data written after the failed Sync follows the normal rule: durable after a Sync.
	d, f := build()
	_, err = f.Write([]byte("FFFF"))
	dskMust(t, err)
	dskMust(t, f.Sync())
	d.PowerLoss(zero)
	if got := dskRead(d, "d", "f"); got != "EEEE\x00\x00\x00\x00FFFF" {
		t.Errorf("data after the failed Sync: %q", got)
	}

	// A partial rewrite: the bytes that are not written again stay lost.
	d, _ = build()
	g = dskOpenAt(t, d, "d", "f")
	_, err = g.Write([]byte("NN"))
	dskMust(t, err)
	dskMust(t, g.Sync())
	d.PowerLoss(zero)
	if got := dskRead(d, "d", "f"); got != "NNEE\x00\x00\x00\x00" {
		t.Errorf("partial rewrite: %q", got)
	}
}

// SF-R2-03: a fault with a number and an operation selects the call only if
// both match. A SyncLost fault never hits a Write.
func TestDiskFaultNumberAndOpMustMatch(t *testing.T) { // AC-11, A-07
	d := NewDisk(1)
	dskMust(t, d.Mkdir("d"))
	f, err := d.CreateExcl("d", "f") // call 1
	dskMust(t, err)
	d.Inject(Fault{N: 2, Op: OpSync, Mode: SyncLost}) // call 2 is a Write
	n, err := f.Write([]byte("abc"))
	if n != 3 || err != nil {
		t.Fatalf("write hit by a Sync fault: n %d, err %v", n, err)
	}
	if got := dskRead(d, "d", "f"); got != "abc" {
		t.Errorf("content %q", got)
	}
	// The same number with the matching operation selects the call.
	d.Inject(Fault{N: 4, Op: OpSync, Mode: SyncLost}) // call 3 is Sync, call 4 is Sync
	dskMust(t, f.Sync())
	if err := f.Sync(); !errors.Is(err, ErrInjected) {
		t.Errorf("fault by number and op: %v", err)
	}
}

// SF-R2-04: an inode that Delete removed does not come back at a power loss.
func TestDiskDeleteSurvivesPowerLoss(t *testing.T) { // AC-11
	for _, pinned := range [][]int{nil, {0}} {
		d := NewDisk(1)
		dskMust(t, d.Mkdir("d"))
		dskPut(t, d, "d", "f.tmp", "new", true)
		dskDirSync(t, d, "d")
		dskMust(t, d.Rename("d", "f.tmp", "f")) // not durable
		dskMust(t, d.Delete("d", "f"))
		d.PowerLoss(PowerLossPlan{Dirs: map[string][]int{"d": pinned}})
		if got := dskDump(d); got != "" {
			t.Errorf("subset %v: the deleted file came back: %q", pinned, got)
		}
	}
}

// SF-R2-05 (a): the seeded choice of a directory reaches each arrangement state.
func TestDiskSeededDirectoryChoiceCoverage(t *testing.T) { // AC-09 (d)
	want := map[string]bool{}
	for _, p := range threeOps(t, 1).Arrangements() {
		want[expectA06(p.Dirs["d"])] = true
	}
	got := map[string]bool{}
	for seed := uint64(1); seed <= 300; seed++ {
		d := threeOps(t, seed)
		d.PowerLoss(PowerLossPlan{})
		s := dskLabels(d, "d")
		if !want[s] {
			t.Fatalf("seed %d: state %q is not an arrangement state", seed, s)
		}
		got[s] = true
	}
	if len(got) != len(want) {
		t.Errorf("seeded choice reached %d of %d states: %v", len(got), len(want), got)
	}
}

// SF-R2-05 (b): a process crash keeps the current state after a truncating
// open and after a failed Sync.
func TestDiskProcessCrashAfterTruncateAndFailedSync(t *testing.T) { // AC-09 (a)
	d := NewDisk(1)
	dskMust(t, d.Mkdir("d"))
	dskPut(t, d, "d", "f", "AAAA", true)
	dskDirSync(t, d, "d")
	f, err := d.OpenWrite("d", "f", true)
	dskMust(t, err)
	d.ProcessCrash()
	if got := dskRead(d, "d", "f"); got != "" {
		t.Errorf("after the truncating open and PC: %q", got)
	}
	if _, err := f.Write([]byte("x")); !errors.Is(err, fs.ErrClosed) {
		t.Errorf("handle of an earlier epoch: %v", err)
	}

	e := NewDisk(1)
	dskMust(t, e.Mkdir("d"))
	g, err := e.CreateExcl("d", "f")
	dskMust(t, err)
	_, err = g.Write([]byte("DDDD"))
	dskMust(t, err)
	e.Inject(Fault{Op: OpSync, Path: "d/f", Mode: SyncLost})
	if err := g.Sync(); !errors.Is(err, ErrInjected) {
		t.Fatalf("Sync: %v", err)
	}
	e.ProcessCrash()
	if got := dskRead(e, "d", "f"); got != "DDDD" {
		t.Errorf("after the failed Sync and PC: %q", got)
	}
}

// SF-R2-05 (c): a write fault selected by the call number, in both modes.
func TestDiskWriteFaultByNumber(t *testing.T) { // AC-11
	for _, effect := range []bool{false, true} {
		d := NewDisk(1)
		dskMust(t, d.Mkdir("d"))
		f, err := d.CreateExcl("d", "f") // call 1
		dskMust(t, err)
		mode, want, wn := NoEffect, "", 0
		if effect {
			mode, want, wn = EffectOccurred, "ab", 2
		}
		d.Inject(Fault{N: 2, Op: OpWrite, Mode: mode, Prefix: 2})
		n, err := f.Write([]byte("abcd")) // call 2
		if !errors.Is(err, ErrInjected) || n != wn || dskRead(d, "d", "f") != want {
			t.Errorf("effect %v: n %d, err %v, content %q", effect, n, err, dskRead(d, "d", "f"))
		}
		if n, err := f.Write([]byte("z")); err != nil || n != 1 {
			t.Errorf("one shot: %d, %v", n, err)
		}
	}
}

// SF-R2-05 (d): a truncation is durable after a Sync, with the torn part pinned.
func TestDiskTruncationDurableAfterSync(t *testing.T) { // AC-09 (c)
	for _, form := range []TornForm{TornZero, TornPrefix, TornGarbage} {
		d := NewDisk(1)
		dskMust(t, d.Mkdir("d"))
		dskPut(t, d, "d", "f", "AAAAAAAA", true)
		dskDirSync(t, d, "d")
		f, err := d.OpenWrite("d", "f", true)
		dskMust(t, err)
		_, err = f.Write([]byte("BB"))
		dskMust(t, err)
		dskMust(t, f.Sync())
		d.PowerLoss(PowerLossPlan{Torn: Torn{Form: form, K: 1}})
		if got := dskRead(d, "d", "f"); got != "BB" {
			t.Errorf("form %v: %q, want the truncated and synced content", form, got)
		}
	}
}
