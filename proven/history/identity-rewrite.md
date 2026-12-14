# Commit identity rewrite (2026-12-14)

Owner decision: Q-179 (option 2). Before the first public push, the coordinator rewrote the author and committer of each commit that had a second, non-public identity to the owner GitHub noreply identity (`Roman Miakotin <48096131+Adverax@users.noreply.github.com>`). Dates, messages, trees and blobs did not change. The GitHub root commit `f9b89a3` (Initial commit) did not change.

Effect on the records: the records of `proven/` that were written before this date name the old commit IDs (candidates, bases, merges). `commit-map.txt` maps each old commit ID to the new one. A tree ID or a blob ID in a record (for example the code tree of a release, or an approved document blob) is still valid without a map. The hash-protected logs and the evidence records are not edited.

Checks after the rewrite (coordinator): 583 commits before and after; the tree of each new commit equals the tree of its old commit (0 differences); sampled messages and dates equal; the approved blobs README `c62ee3a2…` (Q-167), public TZ `79c570a0…` (Q-168) and design doc `e98089c5…` (Q-142) unchanged; `git log --all --format='%an %ae %cn %ce'` has only the owner noreply identity and the GitHub identity of the root commit. A backup bundle of the state before the rewrite stays outside the repository.
