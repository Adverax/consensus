# Time guard of `make demo-smoke` (demo C-08)

Source: `Makefile` line 153 (`-timeout 35m` = 2100 s) and the `waitFor` limits, sleeps and delays in `e2e/*.go` at candidate 883df33.
The bounds are summed without overlap (an upper bound; some waits share a deadline and end earlier). Builds are not counted (the Go build cache is warm; one cold build of the 3 binaries takes under 1 min in the recorded runs).

| Test | Worst-case bound (s) | Terms |
|---|---|---|
| TestDemo_AC01_MakeDemo | 560 | 180 first log line + 60 height >= 1 + 60 detection + 180 load line + 60 progress + 10 + 10 stop and ports |
| TestDemoSmoke | 502 (472 before this task) | start delays 4 x 3 = 12; 60 height >= 1; 3 x 60 height-1 decided; **30 new start-line wait**; 60 detection; 60 progress sleep; 10 load + 2 x 30 waits + about 30 ctl calls |
| TestDemoAC06_KillRestartCatchUp | 325 | 90 + 30 + 15 down + 10 + 60 + 120 |
| TestWS_AC13a_NoDataFlag | about 10 | no wait; one process start and stop |
| TestWS_AC13b_KillRestart | 105 | 60 + 20 + 10 + 10 + 5 |
| TestAC12b_ThreeOfFourProcessesProgress | about 70 | start delays up to 3 x 2 = 6; 60 height >= 3 |
| **Sum** | **about 1572 s (26.2 min)** | |

Guard: 2100 s. Margin: about 528 s (8.8 min). The new wait adds at most 30 s (1.9 % of the sum); the guard stays at least the sum of the worst-case bounds.
Recorded passing run on this candidate: `REG.demo-smoke` 159 s (see `REG.demo-smoke.log`).
