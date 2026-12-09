# ADR-0005: WAL, sign order and durable consensus state

Status: accepted
Revision: 10 (repairs of the revision 9 confirmation; earlier revisions in `../reviews/` candidates)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2; commit certificate wording per profile r3 (pending OQ-29)
Decision authority / approval: owner, Q-050 (OQ-28, 2026-12-09; content in `proven/architecture/reviews/owner-package-manifest.txt`)
Related requirements / constraints: F-09, S-06, S-F6, T-14, T-15, T-16
Related ADRs / supersedes / superseded by: ADR-0004, ADR-0006

## Context and problem
An honest validator must not sign a conflicting message after a crash, and must keep its lock (RISK-10).

## Considered alternatives
SAAM evaluation: Not necessary: no candidate difference.
- (a) Sign guard only (last signed H/R/step): loses the lock (counterexample DR-2).
- (b) SignIntent with a consensus snapshot before each signature (selected).
- (c) Full input-replay WAL: more code and more replay time.
- (d) A `HeightDone` WAL record: rejected. It is a second height marker that can disagree with the block store. The block store height is the one marker (C5 crash table).
- Persistence variants of (b): (b1) append + fsync with torn-tail recovery (revision 6): rejected — after a power loss a torn write can look like a complete record with a bad CRC and lock the node out (four nodes on one host at the same time); depends on a second fsync of a file whose earlier fsync failed; complex tail rules. (b2) atomic replacement of the segment for each intent: selected — final names hold only complete, fsynced files; each write is a new file; recovery is "delete temps, then validate"; cost O(k²) bytes per height for k intents, small at demo scale (NG-07, NFR-10). (b3) one file per intent: same safety, but gap rules and more files; no value at this scale.

## Decision and rationale
- Option (b2), contracts C5 and C2: one segment per height; step 0 refuses an intent for another height or with a Snap of another height (R7-02); the guard runs first and records the intent when it passes; `Persist` writes the whole segment with `WriteAtomic` (temp with `O_EXCL`, write, fsync, close, rename, directory fsync); the node signs only after `Persist` returns nil; each I/O error on the sign path stops the node; the snapshot is the one directly after the transition that made the action and holds full blocks for the locked and valid values; a segment stores the intents (sign bytes, proposal block) and only the Snap of the last intent (R6-09); guard rule order (1) identical → reuse, (2) lower → refuse, (3) same step, other bytes → refuse.
- Commit order: Decide → `BlockStore.Append` (atomic block file) → `App.Apply` → `WAL.DropBelow(H+1)` → StartHeight.
- Restart (C2): delete temps; sync the `blocks/` and `wal/` directories before reading or acting on any entry (R6-01); B = the contiguous valid block files; a segment above B+1 refuses the start; load and validate segment B+1 (damage refuses the start, no truncation; step 1 made it durable); restored = the segment Snap; the guard loads the intents; `New(restored)` returns the restored timeout and never calls `GetValue`; re-sign through the guard without `Persist`, only after the step-1 directory syncs; the restart `Rewrite` of revisions 7–8 is removed (R7-01); no round is lost.
- Guarantee: no double signature after a process crash or a power loss, if the disk and the OS honor fsync and directory fsync, and if a directory fsync after an earlier directory fsync error does not report false success (residual RISK-16, R6-02). Go on macOS uses `F_FULLFSYNC` for `File.Sync` (the walking skeleton verifies it). Docker Desktop volumes can be weaker: residual RISK-16.
- History: revision 6 — restart fsync, framing rules; revision 5 — guard records at pass, fail-stop; revision 4 — guard before append; revision 3 — restart open and guard rule (1); revision 2 — segments per height, snapshots with blocks.

## Consequences and verification
- Sim tests with the disk model of `skeleton.md` (two crash types, fault injection, fsync-error mode, corruption injection, enumeration of each operation boundary): after each restart — no honest equivocation in the full run; the start succeeds unless the test injected corruption; lock and valid value restored, the next prevote obeys the lock (T-16); start height B+1; a segment above B+1 refuses the start; injected corruption refuses the start.
- Each test has one mutant that must make it fail (W1–W7, B1, B2, T-15 (a)–(g)).
- Limit: the tests prove the protocol against the disk model, not real hardware. A `kill -9` demo test shows only the process-crash path.
- The walking skeleton verifies API behavior only (not power-loss durability, which stays under RISK-16): directory `Sync` returns nil on APFS, Linux ext4 and a Docker named volume (if not, fail-stop makes the node unusable and the design changes before code continues); Go `Sync` on darwin calls `F_FULLFSYNC` also for a directory fd and does not fall back silently; `os.Rename` replaces an existing target on the same file system (R6-08).

## Review and follow-up
Adversarial design review: required (high impact)
Risks: RISK-10 (medium until the wal-signguard crash evidence), RISK-14
POC: none.
Review record: `design-review-1.md` … `design-review-7.md`. Final: confirmation of revision 10 — PASS (`design-review-7c-manifest.txt`; text fix R7-08 after it).
