# Scry run 2026-12-22T08:41:35Z

- Cut: the whole cluster was held still for 328 ms; the points were ready after 1635 ms.
- Settle: 10 of 10 copies had one leader and one data hash within 5000 ms (median 593 ms, slowest 3711 ms). 9 kept the original's leader. All copies were started in 28290 ms.
- Identical start: 33 members of the original and every copy hash their data at revision 1002: agree = true.
- Memory: the copies' machines were given 10.0 GiB; the host's available memory fell by 0.9 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 11 | hibernate | 4 | 156 | 1 | 67 | yes | true |
| 12 | none | 0 | 272 | 0 | 104 | yes | false |
| 13 | pause | 4 | 194 | 2 | 81 | yes | true |
| 14 | crash | 4 | 162 | 1 | 80 | yes | true |

- Replay of copy 11 (hibernate, seed 4): failed again in 2 of 4 runs (copies [15 16 17 18]).
- Replay of copy 13 (pause, seed 2): failed again in 3 of 4 runs (copies [19 20 21 22]).
- Replay of copy 14 (crash, seed 3): failed again in 1 of 4 runs (copies [23 24 25 26]).

Cleanup: every machine, point, disk and network this run made is removed
