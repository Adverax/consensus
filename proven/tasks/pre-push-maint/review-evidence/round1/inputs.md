# Inputs: pre-push-maint, review round 1

Written by `proven:clerk`. Identities from `git rev-parse` (blob IDs).

| Input | Path | Identity |
|---|---|---|
| Task contract, revision 2 | `proven/tasks/pre-push-maint/goal.md` | blob 9437885b1987ca5bf1a27d2878b5a1a5ca7658b3 (`git rev-parse HEAD:proven/tasks/pre-push-maint/goal.md`); status `ready`, approval `mandate r11, issue rule, contract review round 3 PASS` |
| Interface contracts C1..C11 | `proven/architecture/contracts.md` | blob 2d8ea869373e4492bac02f9969baedf5221ded51 at 464512f; last commit that changed it: db080b0 (contracts r22); no change between c7f3841 and 464512f; frozen contracts (task C-02) |
| ADR-0002 | `proven/architecture/adr/ADR-0002-execution-model.md` | blob f45937229a5be385e8ceaf5f6e9e402af5e62c28 at 464512f; no change between c7f3841 and 464512f |
| ADR-0008 | `proven/architecture/adr/ADR-0008-deployment-shape.md` | blob 867c1ff40fdac0c60894ccda81fd7a675bec6f9a at 464512f; no change between c7f3841 and 464512f |
| Threat model, revision 15 | `proven/architecture/threat-model.md` | blob 3e55d6f755a350e5ff4ce98684351a564a60f430 at 464512f (the base blob is 49cae76, revision 14) |
| Profile | `proven/project.md` | blob ac734d723e245ffbdd5413c4c4993795f59ed13e at 464512f (base blob 8546808); r11 with in-place edits |
| `CLAUDE.md` | `CLAUDE.md` | blob d66f1c706bcd9b72c17212fe1116befa25cb4965 at 464512f (base blob aa2b759) |

The ADR and contracts statement "no change between c7f3841 and 464512f" comes from `git diff --stat c7f3841 464512f -- proven/architecture/contracts.md proven/architecture/adr`, which gives no output.

## "Architecture changes" section of `goal.md` (quoted)

> none — the task changes documents, one run option of `make fuzz` and the printed form of the `make test-linux` command. No component, data store, dependency, boundary or ADR changes; the threat model revision states accepted residuals and adds no mitigation in code.

## Other inputs named by the contract

- Owner answers that set the scope: Q-152, Q-153, Q-155, Q-156, Q-157, Q-158, Q-164 (`proven/requirements.md`, answers log).
- Open owner items: OQ-108 (25th recorded log; user name alone in driver records), OQ-109 (ratification RAT-215..RAT-222).
- Assumptions of the contract: A-01..A-06 = RAT-215..RAT-220 (pending); RAT-221 (profile ADR-0008 line) and RAT-222 (threat model r15) were added by the delivery session (pending).
- Contract review: `proven/tasks/pre-push-maint/review.md` (rounds 1 and 2 CHANGES_REQUIRED, round 3 PASS).
- Scope of changes outside `proven/` (task C-02): `CLAUDE.md`, `Makefile`, `README.md` only.
