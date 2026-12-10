# sim-faults: design of the disk port and the sim disk model

Status: accepted (mandate) — coordinator, 2026-12-10, from the `proven:architect` design of delivery session 1. The port part is normative in `proven/architecture/contracts.md` r15 §C11 (RAT-27; first written as RAT-26). This file gives the test API of the sim disk model. The test API is internal to the sim (goal r5 §Interface contracts); the implementer can change names if the behavior stays.

## Placement
- Port: `internal/wal/disk.go` (`wal.Disk`, `wal.File`, `wal.Dir`), exactly as contracts r15 §C11.
- Model: `internal/sim/disk.go` (+ tests), type `*sim.Disk`, with `var _ wal.Disk = (*Disk)(nil)`.
- No new package. No `internal/archtest` rule change. Optional: `TestNodeBinaryHasNoByzantine` (or a new archtest test) also fails when `cmd/node` depends on `internal/sim`.
- ADR: none. The port can move later with a mechanical rename.

## Test API of the sim disk model (proposed form)
```go
func NewDisk(seed uint64) *Disk
func (d *Disk) Mkdir(dir string) error       // test setup: durable empty directory; not a logged op
type CrashKind int                            // PC, PL — the same type as the crash hooks of R-04 (no second enum)
func (d *Disk) ProcessCrash()                 // keep the current state; invalidate all handles (fs.ErrClosed)
type TornForm int                             // TornSeeded (zero value), TornPrefix, TornZero, TornGarbage
type Torn struct{ Form TornForm; K int }      // K only for TornPrefix
type PowerLossPlan struct {
    Torn Torn               // applies to each file with an unsynced range
    Dirs map[string][]int   // dir -> indices into its unsynced-op list, in apply order; absent dir = seeded choice
}
func (d *Disk) PowerLoss(p PowerLossPlan)     // zero plan = all choices seeded
func (d *Disk) Arrangements() []PowerLossPlan // product over dirs of each subset in each order (1, 2, 5, 16 per dir)
func (d *Disk) UnsyncedLen(dir, name string) int
func (d *Disk) Clone() *Disk                  // deep copy, also the random state

type Op int // OpCreateExcl, OpOpenWrite, OpWrite, OpSync, OpClose, OpRename, OpRemove,
            // OpReadFile, OpReadDir, OpOpenDir, OpDirSync, OpDirClose
type FaultMode int // NoEffect, EffectOccurred, SyncLost (SyncLost: OpSync only = the R-06 fsync-error mode)
type Fault struct {
    N      int    // 1-based op number in the log; 0 = match by Op and Path
    Op     Op
    Path   string // "dir/name"; handle ops: the path at open; Rename: "dir/from"; dir ops: dir
    Mode   FaultMode
    Prefix int    // EffectOccurred write: the bytes written
}
var ErrInjected = errors.New("sim disk: injected fault")
func (d *Disk) Inject(f Fault) // one shot: the first matching op returns ErrInjected

func (d *Disk) FlipBit(dir, name string, off int64, bit uint) error // corruption: current and synced content; not logged
func (d *Disk) Cut(dir, name string, off int64) error
func (d *Disk) Delete(dir, name string) error

type OpRecord struct{ Op Op; Path, To string; Failed bool }
func (d *Disk) Log() []OpRecord

// R-07: run proc again on a new disk for each boundary k = 0..n (n = port calls of a full run after setup).
// At boundary k, each call after the k-th gives ErrInjected, has no effect and is not logged.
func Boundaries(seed uint64, setup func(*Disk), proc func(wal.Disk) error) []*Disk // n+1 disks, before the crash
func CrashStates(d *Disk, torns []Torn) []*Disk // the PC state, then each Arrangement × each Torn (PL), on clones
```

## Decisions on points that goal r5 does not give in Go form
1. The port has no directory creation (C5 "a directory cannot be new"). The OS adapter makes directories outside the port (wal-signguard). The model has `Mkdir` for test setup only.
2. `OpenWrite` creates with mode 0600.
3. "Open a directory, `Sync` it and close it" = three port calls, three log entries, three boundaries (the AC-12 hand-written list has three entries for C5 step 7).
4. A-07 "no effect" on a file `Sync` and the R-06 fsync-error mode are two modes (`NoEffect`, `SyncLost`). Under `SyncLost` the data of the failed `Sync` never becomes durable, also after a later `Sync` (R-05, R-06, AC-10).
5. AC-11 "kind and name" for `Write`, `Sync`, `Close`: the name is the path that the handle was opened with.
6. A directory `Sync` after an injected directory `Sync` error is normal in the model (named residual, RISK-16; goal non-goal).
7. Corruption calls are not port ops: they are not logged and do not move op numbers.
8. `Rename(dir, x, x)`: `x` present = nil, no change; absent = `fs.ErrNotExist`. `ReadDir` lists all entries.
9. Determinism: the model iterates directories and files in sorted order, never in map order (C-01).

## Risk note for wal-signguard review
A test in `package wal` cannot import `internal/sim` (import cycle). Check in the wal-signguard review that the T-14 and T-15 tests use `sim.Disk` from an external test package and not a private fake (RISK-20).
