# Changed existing tests: wal-signguard (AC-17, C-04)

Draft by the clerk. Candidate: a090e24. Base: e9faf55.
Command: `git diff e9faf55 a090e24 -- '*_test.go'`. Result: 32 test files differ. 14 files exist at the base and changed (listed below). 18 files are new (not listed).
Deleted test files: `git diff --stat --diff-filter=D e9faf55 a090e24` gives no line. Deleted test functions: the diff has 0 lines that start with `-func Test`. Renamed files: none (`git diff --name-status` shows only M and A for `*_test.go`).
C-04 categories (goal): (a) the assertion depends on the exact frames, timer events, event counts or digests of a run with a crash; (b) a test helper or test double needs the interface change; (c) a stronger or added assertion.
The category is the one that the code comments or the commit text give, or the one that the clerk infers from the change. "Inferred" marks the second case.

## Summary

| Result | Items |
|---|---|
| An assertion removed | none |
| An assertion weakened | one at a090e24 (the test discriminates less): `internal/node/retransmit_test.go` `TestRT_AC01_TickSendsOwnProposalsThenKnownVotes`, see section 3. Coordinator note (candidate 193ff0579b): the new test `TestRT_AC01_b_TickSendsOwnProposalsSortedByRound` (commit 4f4a7b5) puts own proposals of rounds 2, 0, 1 into the retransmission set and asserts the order 0, 1, 2; it fails when the sort is removed. The sort check is thus kept at the candidate. |
| An assertion made stronger | `TestAC07_CrashRestart`; `TestComposeSmoke`; `checkStoredChain` (runtime) |
| Interface or helper change only | the other changed functions |
| New tests inside a changed file | `TestWS_NoDataFlagUsage` (cmd/node); `TestInv7_A03_CheckSnapshotGivesTheRuleWithoutPanic` (consensus) |

## 1. Files and functions that changed (by file)

### 1.1 `cmd/node/main_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `TestUsageErrors` (case "missing files") | `{"-genesis", filepath.Join(dir, "g.json"), "-key", filepath.Join(dir, "k"), "-index", "0"}` | same arguments plus `"-data", filepath.Join(dir, "d")` | (b) the flag `-data` is required (the code comment says so) | Same. The loop still expects `code != 2`. The case still tests the missing-files error, not the missing flag. |
| `TestUsageErrors` (case "negative index") | `{"-genesis", "g", "-key", "k", "-index", "-1"}` | same plus `"-data", filepath.Join(dir, "d")` | (b) | Same. |
| `TestUsageErrors` (new case "no data flag") | none | `{"-genesis", "g", "-key", "k", "-index", "0"}` | (c) added | Added assertion (same loop: exit code 2). |
| `TestKeyNotLogged` | `[]string{"-genesis", ..., "-key", key, "-index", "0"}` | same plus `"-data", filepath.Join(dir, "d")` | (b) | Same. The checks `code != 2`, `strings.Contains(out.String(), seed)` and `"0600"` stay. |
| `TestWS_NoDataFlagUsage` | new function | exit code 2; output has `usage: node` and `-data <dir>` | (c) | Added. |

### 1.2 `e2e/compose_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `TestComposeSmoke` | The resolved config struct has `Ports` and `Volumes`. It checks published ports and one volume per node. | The struct also has `Command []string`. New checks: `s.Volumes[0].Target != "/data"` is an error; the command must hold `-data` followed by `/data`. New step `compose("down", "-v", "--remove-orphans")` before `compose("up", "-d")`. | (c) stronger (goal AC-13 (c)) | Stronger. Nothing removed. The `down -v` step changes the set-up (no old volume), not an assertion. |

### 1.3 `e2e/e2e_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `startNode` (helper) | `args := append([]string{"-genesis", ..., "-index", fmt.Sprint(i)}, extra...)` | the same list plus `"-data", filepath.Join(dir, fmt.Sprintf("data%d", i))` before `extra...` | (b) the flag `-data` is required | No assertion in the helper. Same. |

### 1.4 `internal/consensus/restore_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `TestInv7_A03_CheckSnapshotGivesTheRuleWithoutPanic` | new function | `CheckSnapshot(&good)` returns ""; a Snap with `LockedBlock = nil` gives a rule that contains "LockedRound is -1 if and only if LockedBlock is nil"; a Snap whose `LockedBlock` has another height gives a rule that contains "LockedBlock must have height H" | (c) added (A-03) | Added. No existing test in the file changed (the diff has only added lines). `TestInv7_AC11_BrokenSnapshotPanics` is unchanged. |

### 1.5 `internal/node` tests (store argument of the node set-up)

Each of these changes one line: the `Store` field of `Deps`.

| File and function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `ingress_test.go` `newRealRig` | `Store: r.store` | `Store: &wal.MemBlocks{MemStore: r.store}` | (b) `BlockStore` now has an error result on `LastHash` and `Load`, and `CleanTemps`, `SyncDir` | Same. No assertion in the helper. |
| `kvapp_test.go` `newKVRig` | `Store: r.store` | `Store: &wal.MemBlocks{MemStore: r.store}` | (b) | Same. |
| `mempool_test.go` `newMP` | `Store: r.store` | `Store: &wal.MemBlocks{MemStore: r.store}` | (b) | Same. The later `r.store.Append(...)` calls on the `MemStore` stay. |
| `node_test.go` `newRig` | `Store: r.store` | `Store: &wal.MemBlocks{MemStore: r.store}` | (b) | Same. |
| `retransmit_split_test.go` `newVTCluster` | `Store: c.stores[i]` | `Store: &wal.MemBlocks{MemStore: c.stores[i]}` | (b) | Same. |

### 1.6 `internal/node/retransmit_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `TestRT_AC01_TickSendsOwnProposalsThenKnownVotes` | Comment: "The proposal of round 1 comes first in the action list: the tick must still order by round." Script: `SendProposal{p1, ... Snap{H:1, R:1}}`, `SendProposal{p0, ... Snap{H:1}}`, `SendVote{own, ... Snap{H:1}}`. Then `first1, first0 := r.net.frames[0], r.net.frames[1] // round 1, round 0 in action order`. | Comment: "The action order is the guard order of C5 (the sign guard refuses a lower (H, R, step) than the highest recorded one; wal-signguard C-04)." Script: `SendProposal{p0}`, `SendVote{own}`, `SendProposal{p1}`. Then `first0, first1 := r.net.frames[0], r.net.frames[2] // round 0, round 1 in action order`. | The change is a script order change. The commit text calls it C-04. It is not one of (a), (b), (c) as the goal words them: the assertion depends on the order of the actions, which the new guard (R-03) now checks. Inferred: closest to (a). | WEAKENED, see section 3. The final checks (`got[0]` equals `first0`, `got[1]` equals `first1`, the votes, the second tick) have the same text. |

### 1.7 `internal/runtime/chaincommit_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `checkStoredChain` | parameter `st *chain.MemStore`; `top, _ := st.Height()` (error ignored); `b, c, ok := st.Load(h)` and `if !ok { ... "height %d: no block" }` | parameter `st *wal.FileBlocks`; `top, err := st.Height()` and an error gives a failure `"height: %v"`; `b, c, err := st.Load(h)` and `if err != nil` gives `"height %d: no block: %v"` | (b) the runtime keeps the chain in `wal.FileBlocks`; (c) the height error now fails the check | Stronger. A height error was ignored before. |
| `TestCC_AC08_ClusterStoresVerifiableChains` | `checkStoredChain(vs, c.g.ChainID, gen, n.rt.store)` | `checkStoredChain(vs, c.g.ChainID, gen, n.rt.blocks)` | (b) the field is renamed and typed | Same. |

### 1.8 `internal/runtime/runtime_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| type `cluster` | fields `interval` and others | adds `dirs [nodes]string`, `hook func(i int, cfg *Config)` and method `dir(i)` (a `t.TempDir()` for each node, made on first use) | (b) `Config.DataDir` is required | No assertion. |
| `cluster.start` | `New(Config{Genesis..., BlockInterval: c.interval, OnStart: ...})` | the `Config` is a variable `cfg` with `DataDir: c.dir(i)`; `c.hook(i, &cfg)` runs if set; then `New(cfg)` | (b) | No assertion. A restart of node i uses the same directory. |

### 1.9 `internal/sim/chaincommit_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| interface `storedChain` | `Load(h types.Height) (types.Block, types.Commit, bool)` | `Load(h types.Height) (types.Block, types.Commit, error)` | (b) | Same. |
| `checkChainR04` | `b, c, ok := st.Load(h)`; `if !ok { ... "height %d: no block" }` | `b, c, err := st.Load(h)`; `if err != nil { ... "height %d: no block: %v" }` | (b) | Same strength: the same failure for the same condition, with the error text added. |

### 1.10 `internal/sim/faults_test.go`

| Function | Old form | New form | Category | Assertion |
|---|---|---|---|---|
| `TestAC07_CrashRestart` (set-up) | `runSim(Config{... Faults: crashFaults(2, at, CrashProcess, restart), Observer: ...})` | the same, plus `onNew` with `s.onRestart`. At each restart it reads a clone of the disk of node 2: `restoredB` = `wal.NewFileBlocks(c, s.gen).Height()`, and `wantSnap` = the Snap of segment `restoredB+1` if `wal.NewFileWAL(c).Load` succeeds. | (a) and (c) | Added data for the new checks. |
| `TestAC07_CrashRestart` (store check) | `if _, _, ok := s.stores[2].Load(h); !ok { t.Errorf("seed %d: block %d of node 2 is not in its store", ...) }` | `if _, _, err := s.stores[2].Load(h); err != nil { t.Errorf("seed %d: block %d of node 2 is not in its store: %v", ...) }` | (b) | Same strength. |
| `TestAC07_CrashRestart` (first action of a node that is not the proposer) | `} else if want := (node.ConsensusTimeout{In: consensus.TimeoutIn{H: next, R: 0, Step: consensus.StepPropose}}); first.Kind != ObsSchedule \|\| first.Timer != node.TimerEvent(want) { t.Errorf("seed %d: first action %+v, want the propose timer of height %d", ...) }` | `want` is `ConsensusTimeout{H: next, R: wantR, Step: wantStep}`. Without a segment on the disk: R 0, step propose, delay 1 s. With a segment: R and step of its Snap, delay `time.Second + R*500ms`. The check is `first.Kind != ObsSchedule \|\| !reflect.DeepEqual(first.Timer, want) \|\| first.DeliverAt != restart+wantDelay`. The test also checks `wantSnap.H == next`. | (a) the timer event of a run with a crash changes with the disk effect. The test comment calls it "C-04 (a), exact form". | Stronger. The old check compared only the kind and the timer. The new check also compares the delivery time and, with a segment, the restored (R, step). The no-segment case keeps the old expectation (propose timer, R 0) and adds the delivery time. |
| `TestAC07_CrashRestart` (new check) | none | `if restoredB != heightAtCrash { t.Errorf("seed %d: the disk of node 2 holds %d blocks at the restart, want %d", ...) }` | (c) added | Added. |
| `TestAC07_CrashRestart` (proposer case) | `if consensus.Proposer(s.vs, next, 0) == 2 { if first.Kind != ObsSend || first.From != 2 || firstKind != recSendPropose {...} }` | Unchanged. | none | Unchanged. The new restored-segment rule is not applied to the proposer case; this is the old check. |

The base test used memory stores that a crash kept. The base restart always began at the propose timer of round 0. With the disk effect (R-06), a restart can restore the Snap of a durable segment.

### 1.11 Other test files that changed at the base

All 14 changed files are in sections 1.1 to 1.10. The files `internal/node/export_test.go`, `internal/sim/helpers_test.go` and the new `ws_*_test.go` files are new files (not changes of existing tests).

## 2. Deleted tests

None. `git diff --stat --diff-filter=D e9faf55 a090e24` prints no line. The diff has no `-func Test` line.

## 3. Weakened or removed assertions

### 3.1 Removed

None. The 7 removed lines of the diff that contain `if` or `t.Error` or `t.Fatal` are all replaced in the same place (see sections 1.1, 1.7, 1.9, 1.10):
- `if !ok {` (runtime chaincommit_test.go) is replaced by `if err != nil {`.
- `if !ok {` (sim chaincommit_test.go) is replaced by `if err != nil {`.
- `if _, _, ok := s.stores[2].Load(h); !ok {` and its `t.Errorf` (sim faults_test.go) are replaced by the `err` form.
- the `else if want := ...` line and its `t.Errorf` (sim faults_test.go) are replaced by the stronger form in 1.10.
- the `if code := run(...)` line in `TestKeyNotLogged` (cmd/node) gets the same condition with `-data` in its arguments.

### 3.2 Weakened

One item: `TestRT_AC01_TickSendsOwnProposalsThenKnownVotes` (`internal/node/retransmit_test.go:52-93`).

- Old: the action list gave the proposal of round 1 first, then the proposal of round 0. The first broadcast order was round 1, round 0. The test then asserted that the tick sends the proposals in ascending round order (round 0, round 1), byte-equal to the first broadcast. So the old test showed that the tick sorts by round (`internal/node/node.go:keepOwn:564-571`) and does not keep the first broadcast order.
- New: the action list is already in ascending round order (round 0, vote, round 1). The first broadcast order and the tick order are the same. A node that kept the proposals in the order of the first broadcast would also pass the new test.
- Result: this test no longer shows that the tick orders by round. The sort in `keepOwn` has no other test (`grep` of the test files for `keepOwn` and "ascending round" finds only the comment of this test).
- Reason (from the code and the comment): the new sign guard refuses a lower (H, R, step) than the highest recorded one (`internal/node/guard.go:check:77-78`). The old script had round 1 first, so the guard would refuse the proposal of round 0. A node with the guard cannot send the proposals in the old order. The restart re-signature also gives ascending order (`internal/node/restart.go:checkIntents:180-181` requires an increasing (R, step)).
- The final assertions of the test are unchanged: the equality of `got[0]` and `got[1]` with the first broadcast frames, the vote frames, and the second tick.

No safety or liveness assertion became weaker in any other changed test.

## 4. Observations that are outside the diff of `*_test.go`

- The test doubles in non-test files also changed: `internal/wal/mem.go` (+67 lines in the diff stat; the types `Mem` and `MemBlocks`) and `internal/node/node.go`. The tests of the base use them. This note does not examine them. They are not in the `*_test.go` diff.
- `internal/sim/faults_test.go` and `internal/node/retransmit_test.go` are the only changed tests whose assertions depend on the run order or on the timer event (C-04 (a)).
