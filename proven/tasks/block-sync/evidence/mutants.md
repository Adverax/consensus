# block-sync AC-16 mutants (A-09) on code commit 9ecfdaf

Method: worktree `bin/bs-mut` (detached at 9ecfdaf). One mutant at a time, applied with an edit, the paired test run with `go test -count=1 -run '<names>' ./internal/<pkg>/`, then the reverse edit; `git -C bin/bs-mut diff --stat` was empty before each next mutant and at the end. No mutant is committed. S16 and S18 are not used. The diffs below show the changed lines only (the hunk context is the same function in the named file).

Result: 21 of 21 mutants killed, 0 survivors.

## S1 accept a response from any `from`
File internal/node/sync.go (`current`)
```
-	return a != nil && a.out && from == Peer(a.order[a.pos])
+	return a != nil && a.out
```
Paired test: `TestSyncAC05_OnlyTheCurrentPeerCounts` (internal/node). Result: killed by TestSyncAC05_OnlyTheCurrentPeerCounts: `sync_test.go:618: (b) another peer: appended [1] height 1 rejected 0 requests [{2 1} {2 2}], want no effect`.

## S2 accept a response from `node.Unknown`
File internal/node/sync.go (`current`)
```
-	return a != nil && a.out && from == Peer(a.order[a.pos])
+	return a != nil && a.out && (from == Peer(a.order[a.pos]) || from == Unknown)
```
Paired tests: `TestSyncAC05_OnlyTheCurrentPeerCounts` (node), `TestAC11_ImpostorResponseHasNoEffectOverTCP` (runtime).
Result: killed by TestSyncAC05_OnlyTheCurrentPeerCounts: `sync_test.go:618: (a) inbound connection: appended [1] height 1 rejected 0 requests [{2 1} {2 2}], want no effect`; and killed by TestAC11_ImpostorResponseHasNoEffectOverTCP: `sync_test.go:432: (c) fake peer 2 read BlockRequest{2}, want 1`.

## S3 no `VerifyCommit` call
File internal/node/sync.go (`check`)
```
-	case !chain.VerifyCommit(n.cfg.Validators, ...
+	case false && !chain.VerifyCommit(n.cfg.Validators, ...
```
Paired test: `TestSyncAC04_InvalidResponsesAreNotCommitted`. Result: killed by TestSyncAC04.../(i)_2f_signatures and /(iii)_non-validator_index: `sync_test.go:567: appended [1] applied [1] height 1, want nothing`.

## S4 the timeout check ignores the request number
File internal/node/sync.go (`onRequestTimeout`)
```
-	if a == nil || !a.out || ev.Attempt != a.id || ev.Req != a.req || ev.H != a.h || n.err != nil {
+	if a == nil || !a.out || ev.Attempt != a.id || ev.H != a.h || n.err != nil {
```
Paired test: `TestSyncAC06_RotationAndTimeouts`. Result: killed by TestSyncAC06_RotationAndTimeouts: `sync_test.go:695: (e) requests [{2 1} {1 1} {3 1}], want the request to 1 to stay outstanding`.

## S5 no `Valid` call
File internal/node/sync.go (`check`)
```
-	case !(ports{n}).Valid(m.Block):
+	case false && !(ports{n}).Valid(m.Block):
```
Paired test: `TestSyncAC04_InvalidResponsesAreNotCommitted`. Result: killed by TestSyncAC04.../(viii)_wrong_StateHash and /(viii)_body_does_not_match_the_header: `sync_test.go:567: appended [1] applied [1] height 1, want nothing`.

## S6 the timeout ignores the attempt ID
File internal/node/sync.go (`onRequestTimeout`)
```
-	if a == nil || !a.out || ev.Attempt != a.id || ev.Req != a.req || ...
+	if a == nil || !a.out || ev.Req != a.req || ...
```
Paired test: `TestSyncAC06_RotationAndTimeouts`. Result: killed by TestSyncAC06_RotationAndTimeouts: `sync_test.go:663: (b) a timeout of another attempt moved the request: [{2 1} {1 1}]`.

## S7 no rotation (always the first peer)
File internal/node/sync.go (`moveOn`)
```
-	a.pos = (a.pos + 1) % len(a.order)
+	a.pos = 0
```
Paired test: `TestSyncAC06_RotationAndTimeouts`. Result: killed by TestSyncAC06_RotationAndTimeouts: `sync_test.go:652: (a) requests [{2 1} {2 1} {2 1}], want [{2 1} {1 1} {3 1}]` (also (d) and (e)).

## S8 the attempt never ends
File internal/node/sync.go (`moveOn`)
```
-	if a.misses >= len(a.order) {
+	if false && a.misses >= len(a.order) {
```
Paired test: `TestSyncAC02_TriggerAAndTheRotation`. Result: killed by TestSyncAC02_TriggerAAndTheRotation: `sync_test.go:367: answer loop does not end`.

## S9 commit path step 1 removed (no `H <= Height()` check)
File internal/node/node.go (`commit`)
```
-	if d.H != h+1 { // step 1: H <= Height() is ignored
+	if false && d.H != h+1 { // step 1: H <= Height() is ignored
```
Paired test: `TestSyncAC08_DecideAndSyncCommitOnce`. Result: killed by TestSyncAC08_DecideAndSyncCommitOnce: `sync_test.go:761: node: stopped: block store append: chain: append of height 1 after 1`.

## S10 no `SyncDelay` restart after an attempt
File internal/node/sync.go (`endAttempt`)
```
-	n.startDelay(first)
+	_ = first
```
Paired test: `TestSyncAC03_TriggerBAndTheSyncDelayTimer`. Result: killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:451: (d) SyncDelay timers 1, want a new one at the end of the attempt`.

## S11 the answer with `Send` in place of `Reply`
File internal/node/sync.go (`serve`)
```
-		n.d.Net.Reply(conn, frame)
+		n.d.Net.Send(0, frame)
```
Paired test: `TestSyncAC01_BlockRequestIsAnsweredWithReply`. Result: killed by TestSyncAC01_BlockRequestIsAnsweredWithReply: `sync_test.go:281: (a) x=1: replies [], want one more on conn 11`.

## S12 the start barrier kept
File internal/runtime/runtime.go (`Run`, at the start)
```
 		if starting { // no wait for the peers (A-05)
+			select {
+			case <-r.tr.Ready():
+			case <-ctx.Done():
+				return nil
+			}
```
Paired test: `TestAC12a_NodeStartsWithNoPeerRunning` (runtime). Result: killed by TestAC12a_NodeStartsWithNoPeerRunning: `runtime_test.go:395: node.Start not called within 1 s with no peer running`.

## S13 no current-connection filter
File internal/runtime/runtime.go (`deliver`)
```
-	if m.From != node.Unknown {
+	if false && m.From != node.Unknown {
```
Paired test: `TestAC10a_OldConnectionFrameIsDroppedByTheRuntime` (runtime). Result: killed by TestAC10a.../old_then_current and /view_update_then_frame_in_one_pass: `sync_test.go:218: height 1 after the response on an old connection, want 0`.

## S14 the sim delivers a reply with `from` = `node.Unknown`
File internal/sim/sim.go (delivery of a reply)
```
-				from, conn = node.Peer(e.from), e.conn
+				from, conn = node.Unknown, e.conn
```
Paired test: `TestAC09a_ReplyReachesTheRequester` (sim). Result: killed by TestAC09a_ReplyReachesTheRequester: `sync_test.go:336: the answer arrives with from -1, want 2`.

## S15 `SyncDelay` never starts
File internal/node/sync.go (`startDelay`)
```
-	if d.running || n.err != nil {
+	if true || d.running || n.err != nil {
```
Paired test: `TestSyncAC03_TriggerBAndTheSyncDelayTimer`. Result: killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:390: (a) SyncDelay timers [] delays [], want one of 1 s for height 1`.

## S17 the first peer of a `SyncDelay` restart in validator order (not buffer order)
File internal/node/sync.go (`endAttempt`)
```
 	first := n.bufferOrder()[0].validator
+	for k := range n.future {
+		first = min(first, k.validator)
+	}
```
Paired test: `TestSyncAC03_TriggerBAndTheSyncDelayTimer`. Result: killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:456: (d) the request after the restart [{1 1}], want one to validator 3` (also (e) line 476).

## S19 a sync commit without commit path step 6 (no `StartHeight{H+1}`, no buffer replay)
File internal/node/node.go (`commit`)
```
-	n.q = append(n.replay(d.H+1), n.q...) // step 6: ...
+	if via == nil {
+		n.q = append(n.replay(d.H+1), n.q...) // step 6
+	}
```
Paired test: `TestSyncAC07_CatchUpInOrder`. Result: killed by TestSyncAC07_CatchUpInOrder: `sync_test.go:723: core inputs 0`. (A first build of the mutant had a comment syntax error; it was fixed before the run that is recorded here.)

## S20 the sim delivers a reply whose connection is closed
File internal/sim/sim.go (delivery of a reply)
```
-				if !ok || rq != e.node || rp != e.from || s.inst[rq] != rqi || s.inst[rp] != rpi {
+				if !ok || rq != e.node || rp != e.from || (false && (s.inst[rq] != rqi || s.inst[rp] != rpi)) {
```
Paired tests: `TestAC09c_ReplyToACrashedInstanceIsNotDelivered` (and `TestAC10b_AnswerOverARestartHasNoEffect`). Result: killed by TestAC09c: `sync_test.go:382: answer delivered 1 times, lost as closed 0 times; want 0 and 1`; also killed by TestAC10b: `sync_test.go:486: node 1 committed height 2 from node 3: the answer of the old connection was accepted`. (A first form of the edit, `false && !ok || ...`, did not disable the whole check; it was replaced by the form above before the recorded run.)

## S21 no record of the sync source
File internal/sim/sim.go (`recStore.Append`)
```
-		r.s.record(recSync, r.self, append(d, byte(r.s.armedPeer[r.self])))
+		_ = d
```
Paired test: `TestAC14a_LostDecisionIsCaughtUpBySync` (sim). Result: killed by TestAC14a_LostDecisionIsCaughtUpBySync: `sync_test.go:499: node 3: no sync commit of height 2 (commit records [1 2 3 4 5 6 7 8 9 10])`.

## S22 a running `SyncDelay` keeps its old first peer at the end of an attempt
File internal/node/sync.go (`endAttempt`)
```
-		n.sync.delay.first = first
 		return
```
Paired test: `TestSyncAC03_TriggerBAndTheSyncDelayTimer`. Result: killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:476: (e) the request after S1 fired [{1 1}], want one to validator 3`.

## S23 commit path step 5 removed (`SyncDelay` not stopped at a commit)
File internal/node/node.go (`commit`)
```
-	n.sync.delay.running = false          // step 5: a SyncDelay event of this start has no effect
```
Paired test: `TestSyncAC03_TriggerBAndTheSyncDelayTimer`. Result: killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:409: (c) SyncDelay timers [{1 1}], want a new one for height 2 at once`.

## S24 the undecodable-frame guard counts for any peer
File internal/node/sync.go (`onUndecodable`)
```
-	if n.current(from) {
+	if n.sync.att != nil && n.sync.att.out {
 		n.reject("undecodable")
```
Paired test: `TestSyncAC05_UndecodableFrameOfAnotherPeerHasNoEffect` (cases `Unknown` and `validator 3`; a duplicate-signer raw frame during an attempt with the outstanding request to validator 2). Result: killed in both cases: `sync_test.go:667: rejected 1 requests [{2 1} {1 1}], want no effect` and `sync_test.go:671: after the timeout requests [{2 1} {1 1} {3 1}], want the request to move to 1`. Without the mutant the test passes. Reverted with the Edit tool.

## S25 the current outbound connection is not the newest at the time the reader starts
File internal/transport/transport.go (`session`)
Form (a), the first connection stays current:
```
-	t.cur[p.Index] = cn.id // before the reader starts: its frames see the new ID
+	if _, ok := t.cur[p.Index]; !ok {
+		t.cur[p.Index] = cn.id
+	}
```
Paired tests: `TestTT_S1_02_CurrentConnAfterRedial` (transport, real TCP, 40 redials) and `TestAC11_ResponseOnTheRedialedConnectionIsAccepted` (runtime, real TCP). Result: both killed: `tt_test.go:977: redial 2: frame from 1 on conn 2, CurrentConn = 1 (ok true), want equal` and `sync_test.go:507: timeout (2s) waiting for status height 1`.
Form (b), the `t.cur` assignment moved after the start of the reader goroutine (`markUp` and the defers kept before the goroutine):
```
-	t.mu.Lock(); t.cur[p.Index] = cn.id; t.mu.Unlock()      (before markUp and the reader)
+	(the same three lines after the `go func() { ... t.read(...) }()` statement)
```
Result: the transport test failed in 1 of 10 runs (`-count=10 -race`, same message as form (a), a race window); the runtime test passed in 3 of 3 runs. Form (b) is a race, so no test can kill it each time; form (a) is killed each time. Without the mutants both tests pass (runtime 3 of 3, transport 10 of 10). Reverted with the Edit tool; `git diff` shows only the repairs.

## Rerun on candidate 42d4bdc

Worktree `bin/bs-mut2` (detached at 42d4bdc). One mutant at a time, applied and reverted with the Edit tool; `git -C bin/bs-mut2 diff --stat` was empty after each revert and at the end. Same diffs as above, adapted to the current code (`startDelay` uses `n.Height()+1`; `session` sets `cur` after `open` and before `markUp`). Result: 6 of 6 killed, 0 survivors.

| Mutant | Applied diff | Paired test | Result |
|---|---|---|---|
| S10 | `endAttempt`: `n.startDelay(first)` -> `_ = first` | `TestSyncAC03_TriggerBAndTheSyncDelayTimer` (node) | killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:457: (d) SyncDelay timers 1, want a new one at the end of the attempt` |
| S15 | `startDelay`: `if d.running` -> `if true \|\| d.running` | same | killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:396: (a) SyncDelay timers [] delays [], want one of 1 s for height 1` |
| S22 | `endAttempt`: line `n.sync.delay.first = first` removed (the `return` kept) | same | killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:482: (e) the request after S1 fired [{1 1}], want one to validator 3` |
| S23 | `commit`: line `n.sync.delay.running = false` (step 5) removed | same | killed by TestSyncAC03_TriggerBAndTheSyncDelayTimer: `sync_test.go:415: (c) SyncDelay timers [{1 1}], want a new one for height 2 at once` |
| S13 | `deliver`: `if m.From != node.Unknown {` -> `if false && m.From != node.Unknown {` | `TestAC10a_OldConnectionFrameIsDroppedByTheRuntime` (runtime) | killed by TestAC10a.../old_then_current and /view_update_then_frame_in_one_pass: `sync_test.go:218: height 1 after the response on an old connection, want 0` |
| S25a | `session`: `t.cur[p.Index] = cn.id` -> `if _, ok := t.cur[p.Index]; !ok { t.cur[p.Index] = cn.id }` | `TestTT_S1_02_CurrentConnAfterRedial` (transport), `TestAC11_ResponseOnTheRedialedConnectionIsAccepted` (runtime) | both killed: `tt_test.go:977: redial 2: frame from 1 on conn 2, CurrentConn = 1 (ok true), want equal`; `sync_test.go:507: timeout (2s) waiting for status height 1` |
