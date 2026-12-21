# Scry run 2026-12-21T22:52:28Z

- Cut: the whole cluster was held still for 434 ms; the points were ready after 2738 ms.
- Settle: 20 of 20 copies had one leader and one data hash within 5000 ms (median 1275 ms, slowest 2227 ms). 20 kept the original's leader. All copies were started in 15776 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1002: agree = true.
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 1.7 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 21 | hibernate | 4 | 141 | 0 | 60 | yes | false |
| 22 | hibernate | 4 | 270 | 1 | 80 | yes | true |
| 23 | pause | 4 | 221 | 1 | 74 | yes | true |
| 24 | pause | 4 | 208 | 1 | 77 | yes | true |
| 25 | crash | 4 | 234 | 1 | 80 | yes | true |
| 26 | none | 0 | 350 | 0 | 102 | yes | false |
| 27 | none | 0 | 349 | 0 | 104 | yes | false |
| 28 | crash | 4 | 237 | 1 | 77 | yes | true |

- Replay of copy 22 (hibernate, seed 4): failed again in 3 of 4 runs (copies [29 30 31 32]).
- Replay of copy 23 (pause, seed 6): failed again in 3 of 4 runs (copies [33 34 35 36]).
- Replay of copy 24 (pause, seed 2): failed again in 4 of 4 runs (copies [37 38 39 40]).
- Replay of copy 25 (crash, seed 7): failed again in 1 of 4 runs (copies [41 42 43 44]).
- Replay of copy 28 (crash, seed 3): failed again in 3 of 4 runs (copies [45 46 47 48]).

Cleanup: removed the last 4 machines and every point, disk and network made
