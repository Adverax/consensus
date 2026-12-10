package sim

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	"path"
	"sort"
	"strings"

	"github.com/adverax/consensus/internal/wal"
)

// This file is the sim disk model (skeleton.md, test strategy, row
// "Crash/restart"; goal sim-faults R-05..R-07). It implements the disk port of
// contract C11 (wal.Disk) and adds a test API. The package comment of sim.go
// lists the test API. The model is deterministic: all choices come from the
// seed, and map order never affects a result (maps are read through sorted
// names, and the loops over a map do not depend on the order).

var _ wal.Disk = (*Disk)(nil)

// Op is a disk port operation.
type Op int

const (
	OpCreateExcl Op = iota + 1
	OpOpenWrite
	OpWrite
	OpSync
	OpClose
	OpRename
	OpRemove
	OpReadFile
	OpReadDir
	OpOpenDir
	OpDirSync
	OpDirClose
)

// FaultMode says what an injected error does.
type FaultMode int

const (
	NoEffect       FaultMode = iota // the state is as before the call
	EffectOccurred                  // the state is as after a successful call (a write: a prefix)
	SyncLost                        // OpSync only: the error mode of R-06; the data of this Sync never becomes durable
)

// Fault is a one-shot injected error. N > 0 selects the call by its 1-based
// number in the log, and if Op is set the call must also have this Op; N = 0
// selects the first call with this Op and Path.
// Path is "dir/name"; handle operations use the path of the open; Rename uses
// "dir/from"; directory operations use dir.
type Fault struct {
	N      int
	Op     Op
	Path   string
	Mode   FaultMode
	Prefix int // EffectOccurred write: the number of bytes written
}

// ErrInjected is the error of an injected fault.
var ErrInjected = errors.New("sim disk: injected fault")

// OpRecord is one port call in the log. Failed is true when it returned an error.
type OpRecord struct {
	Op     Op
	Path   string
	To     string // Rename: "dir/to"
	Failed bool
}

// TornForm is the form of the torn part of an unsynced range at a power loss.
type TornForm int

const (
	TornSeeded  TornForm = iota // the seed selects the form and k
	TornPrefix                  // keep the first K bytes of the unsynced range
	TornZero                    // each byte of the unsynced range reads as zero
	TornGarbage                 // each byte of the unsynced range is a seeded random byte
)

// Torn selects the torn part. K applies to TornPrefix only (clamped to the range).
type Torn struct {
	Form TornForm
	K    int
}

// PowerLossPlan pins the choices of a power loss. Dirs maps a directory to the
// indices of its unsynced operations in apply order; an absent directory gets a
// seeded choice. The zero plan is all choices seeded.
type PowerLossPlan struct {
	Torn Torn
	Dirs map[string][]int
}

// span is the byte range [lo, hi).
type span struct{ lo, hi int }

// spans is a set of bytes: sorted, disjoint, not touching, not empty. The
// methods return a new value and never change the slice that they get.
type spans []span

// add returns the set with the bytes of s.
func (ss spans) add(s span) spans {
	if s.hi <= s.lo {
		return ss
	}
	var out spans
	placed := false
	for _, x := range ss {
		switch {
		case x.hi < s.lo:
			out = append(out, x)
		case x.lo > s.hi:
			if !placed {
				out, placed = append(out, s), true
			}
			out = append(out, x)
		default: // overlaps or touches
			s = span{min(s.lo, x.lo), max(s.hi, x.hi)}
		}
	}
	if !placed {
		out = append(out, s)
	}
	return out
}

// addAll returns the union of two sets.
func (ss spans) addAll(o spans) spans {
	for _, x := range o {
		ss = ss.add(x)
	}
	return ss
}

// remove returns the set without the bytes of s.
func (ss spans) remove(s span) spans {
	var out spans
	for _, x := range ss {
		if x.hi <= s.lo || x.lo >= s.hi {
			out = append(out, x)
			continue
		}
		if x.lo < s.lo {
			out = append(out, span{x.lo, s.lo})
		}
		if x.hi > s.hi {
			out = append(out, span{s.hi, x.hi})
		}
	}
	return out
}

// clip returns the set without the bytes at or after n.
func (ss spans) clip(n int) spans { return ss.remove(span{n, 1 << 62}) }

// size is the number of bytes in the set.
func (ss spans) size() int {
	t := 0
	for _, x := range ss {
		t += x.hi - x.lo
	}
	return t
}

type inode struct {
	id     int
	cur    []byte
	synced []byte
	dirty  spans // bytes written since the last Sync
	lost   spans // bytes of a failed Sync (SyncLost): never durable unless written again
	gone   bool  // removed by Delete
}

// unsynced is the set of the unsynced bytes of the file: written since the last
// Sync, or lost by a failed Sync.
func (n *inode) unsynced() spans { return n.dirty.addAll(n.lost).clip(len(n.cur)) }

type opKind int

const (
	opCreate opKind = iota + 1
	opUnlink
	opRename
)

// dirOp is one unsynced directory operation (A-06): create = link(name, ino);
// remove = unlink(name); rename = link(to, ino) and unlink(name) in one step.
type dirOp struct {
	kind     opKind
	name, to string
	ino      *inode
}

type dirState struct {
	cur, synced map[string]*inode
	ops         []dirOp
}

func apply(m map[string]*inode, op dirOp) {
	switch op.kind {
	case opCreate:
		if !op.ino.gone {
			m[op.name] = op.ino
		}
	case opUnlink:
		delete(m, op.name)
	case opRename:
		if !op.ino.gone {
			m[op.to] = op.ino
		}
		if m[op.name] == op.ino {
			delete(m, op.name)
		}
	}
}

// Disk is the sim disk model.
type Disk struct {
	pcg    *rand.PCG
	rng    *rand.Rand
	inodes []*inode
	dirs   map[string]*dirState
	epoch  int // handles of an earlier epoch are closed
	log    []OpRecord
	faults []Fault
	limit  int // >= 0: only this many calls are served (Boundaries)
}

// NewDisk returns an empty disk. All random choices come from seed.
func NewDisk(seed uint64) *Disk {
	pcg := rand.NewPCG(seed, 0x6469736b6d6f6465)
	return &Disk{pcg: pcg, rng: rand.New(pcg), dirs: map[string]*dirState{}, limit: -1}
}

// Mkdir makes a durable empty directory. It is test setup, not a port call.
func (d *Disk) Mkdir(dir string) error {
	if !fs.ValidPath(dir) {
		return pathErr("mkdir", dir, fs.ErrInvalid)
	}
	if d.dirs[dir] != nil {
		return pathErr("mkdir", dir, fs.ErrExist)
	}
	d.dirs[dir] = &dirState{cur: map[string]*inode{}, synced: map[string]*inode{}}
	return nil
}

func pathErr(op, p string, err error) error { return &fs.PathError{Op: op, Path: p, Err: err} }

func (d *Disk) sortedDirs() []string {
	names := make([]string, 0, len(d.dirs))
	for n := range d.dirs {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func sortedNames(m map[string]*inode) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Clone returns a deep copy, also of the random state. Handles are not copied.
func (d *Disk) Clone() *Disk {
	b, err := d.pcg.MarshalBinary()
	if err != nil {
		panic(err)
	}
	pcg := new(rand.PCG)
	if err := pcg.UnmarshalBinary(b); err != nil {
		panic(err)
	}
	c := &Disk{pcg: pcg, rng: rand.New(pcg), dirs: map[string]*dirState{}, epoch: d.epoch, limit: d.limit}
	for _, n := range d.inodes {
		m := *n
		m.cur = append([]byte(nil), n.cur...)
		m.synced = append([]byte(nil), n.synced...)
		c.inodes = append(c.inodes, &m)
	}
	cp := func(m map[string]*inode) map[string]*inode {
		r := make(map[string]*inode, len(m))
		for k, v := range m {
			r[k] = c.inodes[v.id]
		}
		return r
	}
	for name, ds := range d.dirs {
		nd := &dirState{cur: cp(ds.cur), synced: cp(ds.synced)}
		for _, op := range ds.ops {
			if op.ino != nil {
				op.ino = c.inodes[op.ino.id]
			}
			nd.ops = append(nd.ops, op)
		}
		c.dirs[name] = nd
	}
	c.log = append([]OpRecord(nil), d.log...)
	c.faults = append([]Fault(nil), d.faults...)
	return c
}

// Log returns a copy of the log of port calls.
func (d *Disk) Log() []OpRecord { return append([]OpRecord(nil), d.log...) }

// Inject adds a one-shot fault: the first matching call returns an error.
func (d *Disk) Inject(f Fault) {
	if f.Mode == SyncLost && f.Op != OpSync {
		panic("sim disk: SyncLost applies to OpSync only")
	}
	d.faults = append(d.faults, f)
}

// begin logs a call and returns the fault that selects it. blocked is true when
// the boundary limit stops the call (it is not logged).
func (d *Disk) begin(op Op, p, to string) (idx int, f *Fault, blocked bool) {
	if d.limit >= 0 && len(d.log) >= d.limit {
		return 0, nil, true
	}
	d.log = append(d.log, OpRecord{Op: op, Path: p, To: to})
	idx = len(d.log) - 1
	for i, ft := range d.faults {
		if (ft.N > 0 && ft.N == idx+1 && (ft.Op == 0 || ft.Op == op)) || (ft.N == 0 && ft.Op == op && ft.Path == p) {
			d.faults = append(d.faults[:i:i], d.faults[i+1:]...)
			return idx, &ft, false
		}
	}
	return idx, nil, false
}

// call runs one port operation with logging and fault injection. run gets the
// selected fault (nil if none, never NoEffect).
func (d *Disk) call(op Op, p, to string, run func(f *Fault) error) error {
	idx, f, blocked := d.begin(op, p, to)
	if blocked {
		return ErrInjected
	}
	var err error
	if f != nil && f.Mode == NoEffect {
		err = ErrInjected
	} else {
		err = run(f)
		if err == nil && f != nil && f.Mode == EffectOccurred {
			err = ErrInjected
		}
	}
	d.log[idx].Failed = err != nil
	return err
}

func validName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.Contains(name, "/")
}

// lookup checks dir and the names, in the order of C11: invalid, then absent dir.
func (d *Disk) lookup(op, dir string, names ...string) (*dirState, error) {
	if !fs.ValidPath(dir) {
		return nil, pathErr(op, dir, fs.ErrInvalid)
	}
	for _, n := range names {
		if !validName(n) {
			return nil, pathErr(op, path.Join(dir, n), fs.ErrInvalid)
		}
	}
	ds := d.dirs[dir]
	if ds == nil {
		return nil, pathErr(op, dir, fs.ErrNotExist)
	}
	return ds, nil
}

func (d *Disk) newInode(ds *dirState, name string) *inode {
	n := &inode{id: len(d.inodes)}
	d.inodes = append(d.inodes, n)
	ds.cur[name] = n
	ds.ops = append(ds.ops, dirOp{kind: opCreate, name: name, ino: n})
	return n
}

// CreateExcl implements wal.Disk.
func (d *Disk) CreateExcl(dir, name string) (wal.File, error) {
	var h *fileHandle
	p := path.Join(dir, name)
	err := d.call(OpCreateExcl, p, "", func(*Fault) error {
		ds, err := d.lookup("create", dir, name)
		if err != nil {
			return err
		}
		if ds.cur[name] != nil {
			return pathErr("create", p, fs.ErrExist)
		}
		h = &fileHandle{d: d, epoch: d.epoch, ino: d.newInode(ds, name), path: p}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return h, nil
}

// OpenWrite implements wal.Disk.
func (d *Disk) OpenWrite(dir, name string, truncate bool) (wal.File, error) {
	var h *fileHandle
	p := path.Join(dir, name)
	err := d.call(OpOpenWrite, p, "", func(*Fault) error {
		ds, err := d.lookup("open", dir, name)
		if err != nil {
			return err
		}
		n := ds.cur[name]
		if n == nil {
			n = d.newInode(ds, name)
		} else if truncate {
			// A truncation is not durable until a durable Sync.
			n.cur = nil
			n.dirty, n.lost = nil, nil
		}
		h = &fileHandle{d: d, epoch: d.epoch, ino: n, path: p}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return h, nil
}

// Rename implements wal.Disk.
func (d *Disk) Rename(dir, from, to string) error {
	return d.call(OpRename, path.Join(dir, from), path.Join(dir, to), func(*Fault) error {
		ds, err := d.lookup("rename", dir, from, to)
		if err != nil {
			return err
		}
		n := ds.cur[from]
		if n == nil {
			return pathErr("rename", path.Join(dir, from), fs.ErrNotExist)
		}
		if from == to {
			return nil
		}
		ds.cur[to] = n
		delete(ds.cur, from)
		ds.ops = append(ds.ops, dirOp{kind: opRename, name: from, to: to, ino: n})
		return nil
	})
}

// Remove implements wal.Disk.
func (d *Disk) Remove(dir, name string) error {
	return d.call(OpRemove, path.Join(dir, name), "", func(*Fault) error {
		ds, err := d.lookup("remove", dir, name)
		if err != nil {
			return err
		}
		if ds.cur[name] == nil {
			return pathErr("remove", path.Join(dir, name), fs.ErrNotExist)
		}
		delete(ds.cur, name)
		ds.ops = append(ds.ops, dirOp{kind: opUnlink, name: name})
		return nil
	})
}

// ReadFile implements wal.Disk.
func (d *Disk) ReadFile(dir, name string) ([]byte, error) {
	var out []byte
	err := d.call(OpReadFile, path.Join(dir, name), "", func(*Fault) error {
		ds, err := d.lookup("read", dir, name)
		if err != nil {
			return err
		}
		n := ds.cur[name]
		if n == nil {
			return pathErr("read", path.Join(dir, name), fs.ErrNotExist)
		}
		out = append([]byte{}, n.cur...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ReadDir implements wal.Disk.
func (d *Disk) ReadDir(dir string) ([]string, error) {
	var out []string
	err := d.call(OpReadDir, dir, "", func(*Fault) error {
		ds, err := d.lookup("readdir", dir)
		if err != nil {
			return err
		}
		out = sortedNames(ds.cur)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// OpenDir implements wal.Disk.
func (d *Disk) OpenDir(dir string) (wal.Dir, error) {
	var h *dirHandle
	err := d.call(OpOpenDir, dir, "", func(*Fault) error {
		ds, err := d.lookup("opendir", dir)
		if err != nil {
			return err
		}
		h = &dirHandle{d: d, epoch: d.epoch, ds: ds, dir: dir}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return h, nil
}

type fileHandle struct {
	d      *Disk
	epoch  int
	ino    *inode
	path   string
	pos    int
	closed bool
}

func (h *fileHandle) check(op string) error {
	if h.closed || h.epoch != h.d.epoch {
		return pathErr(op, h.path, fs.ErrClosed)
	}
	return nil
}

func (h *fileHandle) Write(p []byte) (int, error) {
	n := 0
	err := h.d.call(OpWrite, h.path, "", func(f *Fault) error {
		if err := h.check("write"); err != nil {
			return err
		}
		n = len(p)
		if f != nil {
			n = min(max(f.Prefix, 0), len(p))
		}
		ino := h.ino
		if end := h.pos + n; end > len(ino.cur) {
			ino.cur = append(ino.cur, make([]byte, end-len(ino.cur))...)
		}
		copy(ino.cur[h.pos:], p[:n])
		if n > 0 {
			w := span{h.pos, h.pos + n}
			ino.dirty = ino.dirty.add(w)
			ino.lost = ino.lost.remove(w) // written again: the normal rule applies
		}
		h.pos += n
		return nil
	})
	return n, err
}

func (h *fileHandle) Sync() error {
	return h.d.call(OpSync, h.path, "", func(f *Fault) error {
		if err := h.check("sync"); err != nil {
			return err
		}
		if f != nil && f.Mode == SyncLost {
			h.ino.lost = h.ino.lost.addAll(h.ino.dirty)
			h.ino.dirty = nil
			return ErrInjected
		}
		h.ino.sync()
		return nil
	})
}

// sync makes the current content durable, except the data of a failed Sync.
func (n *inode) sync() {
	size := len(n.cur)
	lost := n.lost.clip(size)
	if k := len(lost); k > 0 && lost[k-1].hi >= size { // the end of the file is lost
		size = max(lost[k-1].lo, min(len(n.synced), size))
	}
	ns := make([]byte, size)
	copy(ns, n.cur)
	for _, l := range lost {
		for i := l.lo; i < min(l.hi, size); i++ {
			ns[i] = 0
			if i < len(n.synced) {
				ns[i] = n.synced[i]
			}
		}
	}
	n.synced = ns
	n.dirty = nil
}

func (h *fileHandle) Close() error {
	return h.d.call(OpClose, h.path, "", func(*Fault) error {
		if err := h.check("close"); err != nil {
			return err
		}
		h.closed = true
		return nil
	})
}

type dirHandle struct {
	d      *Disk
	epoch  int
	ds     *dirState
	dir    string
	closed bool
}

func (h *dirHandle) check(op string) error {
	if h.closed || h.epoch != h.d.epoch {
		return pathErr(op, h.dir, fs.ErrClosed)
	}
	return nil
}

func (h *dirHandle) Sync() error {
	return h.d.call(OpDirSync, h.dir, "", func(*Fault) error {
		if err := h.check("syncdir"); err != nil {
			return err
		}
		h.ds.synced = make(map[string]*inode, len(h.ds.cur))
		for k, v := range h.ds.cur {
			h.ds.synced[k] = v
		}
		h.ds.ops = nil
		return nil
	})
}

func (h *dirHandle) Close() error {
	return h.d.call(OpDirClose, h.dir, "", func(*Fault) error {
		if err := h.check("closedir"); err != nil {
			return err
		}
		h.closed = true
		return nil
	})
}

// ProcessCrash is a process crash (PC): the page cache stays, so the current
// state stays. All handles are closed.
func (d *Disk) ProcessCrash() { d.epoch++ }

// UnsyncedLen is the length of the unsynced range of a file (0 if none or absent).
func (d *Disk) UnsyncedLen(dir, name string) int {
	if ds := d.dirs[dir]; ds != nil {
		if n := ds.cur[name]; n != nil {
			return n.unsynced().size()
		}
	}
	return 0
}

// PowerLoss is a power loss (PL). Files return to their synced content plus
// the torn part of the unsynced range; each directory returns to its synced
// entries plus a subset of its unsynced operations in some order (A-06).
// All handles are closed.
func (d *Disk) PowerLoss(p PowerLossPlan) {
	d.epoch++
	for _, name := range d.sortedDirs() {
		ds := d.dirs[name]
		var idx []int
		if pinned, ok := p.Dirs[name]; ok {
			idx = pinned
		} else {
			idx = d.seededChoice(len(ds.ops))
		}
		m := make(map[string]*inode, len(ds.synced))
		for k, v := range ds.synced {
			m[k] = v
		}
		for _, i := range idx {
			apply(m, ds.ops[i])
		}
		for k, v := range m { // an inode that Delete removed does not come back
			if v.gone {
				delete(m, k)
			}
		}
		ds.cur, ds.ops = m, nil
		ds.synced = make(map[string]*inode, len(m))
		for k, v := range m {
			ds.synced[k] = v
		}
	}
	for _, n := range d.inodes {
		n.powerLoss(d.rng, p.Torn)
	}
}

// seededChoice picks a subset of m operations, in a shuffled order.
func (d *Disk) seededChoice(m int) []int {
	var idx []int
	for i := 0; i < m; i++ {
		if d.rng.IntN(2) == 1 {
			idx = append(idx, i)
		}
	}
	d.rng.Shuffle(len(idx), func(a, b int) { idx[a], idx[b] = idx[b], idx[a] })
	return idx
}

func (n *inode) powerLoss(rng *rand.Rand, t Torn) {
	res := append([]byte(nil), n.synced...)
	if s := n.unsynced(); len(s) > 0 {
		m := s.size()
		form, k := t.Form, t.K
		if form == TornSeeded {
			form = TornForm(1 + rng.IntN(3))
			k = rng.IntN(m + 1)
		}
		k = min(max(k, 0), m)
		// The torn part is the unsynced bytes only, in file order. Prefix keeps
		// the first k of them; the other bytes keep their synced value, or are
		// absent past the synced length. The file ends at the larger of the
		// synced length and the end of the last kept byte.
		idx := 0
		for _, sp := range s {
			for i := sp.lo; i < sp.hi; i++ {
				var b byte
				switch form {
				case TornPrefix:
					if idx >= k {
						continue
					}
					b = n.cur[i]
				case TornGarbage:
					b = byte(rng.UintN(256))
				}
				idx++
				if i >= len(res) {
					res = append(res, make([]byte, i+1-len(res))...)
				}
				res[i] = b
			}
		}
	}
	n.cur, n.synced = res, append([]byte(nil), res...)
	n.dirty, n.lost = nil, nil
}

// Arrangements lists the directory choices of a power loss: the product over
// the directories of each subset of the unsynced operations in each order
// (1, 2, 5 and 16 for 0, 1, 2 and 3 operations in one directory). Torn is
// not set.
func (d *Disk) Arrangements() []PowerLossPlan {
	plans := []PowerLossPlan{{Dirs: map[string][]int{}}}
	for _, name := range d.sortedDirs() {
		m := len(d.dirs[name].ops)
		if m == 0 {
			continue
		}
		var next []PowerLossPlan
		for _, p := range plans {
			for _, order := range subsetOrders(m) {
				q := PowerLossPlan{Dirs: make(map[string][]int, len(p.Dirs)+1)}
				for k, v := range p.Dirs {
					q.Dirs[k] = v
				}
				q.Dirs[name] = order
				next = append(next, q)
			}
		}
		plans = next
	}
	return plans
}

// subsetOrders lists each subset of 0..m-1 in each order.
func subsetOrders(m int) [][]int {
	var out [][]int
	for mask := 0; mask < 1<<m; mask++ {
		var sel []int
		for i := 0; i < m; i++ {
			if mask&(1<<i) != 0 {
				sel = append(sel, i)
			}
		}
		out = append(out, permutations(sel)...)
	}
	return out
}

func permutations(s []int) [][]int {
	if len(s) <= 1 {
		return [][]int{append([]int(nil), s...)}
	}
	var out [][]int
	for i := range s {
		rest := append(append([]int(nil), s[:i]...), s[i+1:]...)
		for _, p := range permutations(rest) {
			out = append(out, append([]int{s[i]}, p...))
		}
	}
	return out
}

func (d *Disk) file(dir, name string) (*inode, error) {
	if ds := d.dirs[dir]; ds != nil {
		if n := ds.cur[name]; n != nil {
			return n, nil
		}
	}
	return nil, pathErr("corrupt", path.Join(dir, name), fs.ErrNotExist)
}

// FlipBit flips one bit of a file, in its current and synced content.
func (d *Disk) FlipBit(dir, name string, off int64, bit uint) error {
	n, err := d.file(dir, name)
	if err != nil {
		return err
	}
	if off < 0 || off >= int64(len(n.cur)) || bit > 7 {
		return pathErr("flipbit", path.Join(dir, name), fs.ErrInvalid)
	}
	n.cur[off] ^= 1 << bit
	if off < int64(len(n.synced)) {
		n.synced[off] ^= 1 << bit
	}
	return nil
}

// Cut cuts a file at off, in its current and synced content.
func (d *Disk) Cut(dir, name string, off int64) error {
	n, err := d.file(dir, name)
	if err != nil {
		return err
	}
	if off < 0 || off > int64(len(n.cur)) {
		return pathErr("cut", path.Join(dir, name), fs.ErrInvalid)
	}
	n.cur = n.cur[:off]
	n.synced = n.synced[:min(int(off), len(n.synced))]
	return nil
}

// Delete removes a file from the current and the synced entries, and its
// unsynced links stay without effect.
func (d *Disk) Delete(dir, name string) error {
	n, err := d.file(dir, name)
	if err != nil {
		return err
	}
	n.gone = true
	ds := d.dirs[dir]
	delete(ds.cur, name)
	delete(ds.synced, name)
	return nil
}

// Boundaries runs proc on a new disk for each boundary k = 0..n, where n is the
// number of port calls that a full run of proc makes after setup. At boundary k
// the disk serves the first k calls; each later call returns ErrInjected, has
// no effect and is not logged. The disks are before the crash: give them to
// CrashStates. The error of proc is not examined.
func Boundaries(seed uint64, setup func(*Disk), proc func(wal.Disk) error) []*Disk {
	full := NewDisk(seed)
	setup(full)
	full.log = nil
	_ = proc(full)
	n := len(full.log)
	disks := make([]*Disk, 0, n+1)
	for k := 0; k <= n; k++ {
		d := NewDisk(seed)
		setup(d)
		d.log = nil
		d.limit = k
		_ = proc(d)
		disks = append(disks, d)
	}
	return disks
}

// CrashState is the state of a disk after a crash.
type CrashState struct {
	Type CrashType // CrashProcess, or CrashPower with Plan and Torn
	Plan PowerLossPlan
	Torn Torn
	Disk *Disk
}

// CrashStates gives the state after a process crash, then the state after a
// power loss for each arrangement and each torn form (the seeded form if torns
// is empty). It works on clones. The boundary limit does not apply to them.
func CrashStates(d *Disk, torns []Torn) []CrashState {
	if len(torns) == 0 {
		torns = []Torn{{}}
	}
	pc := d.Clone()
	pc.limit = -1
	pc.ProcessCrash()
	states := []CrashState{{Type: CrashProcess, Disk: pc}}
	for _, plan := range d.Arrangements() {
		for _, t := range torns {
			c := d.Clone()
			c.limit = -1
			plan.Torn = t
			c.PowerLoss(plan)
			states = append(states, CrashState{Type: CrashPower, Plan: plan, Torn: t, Disk: c})
		}
	}
	return states
}
