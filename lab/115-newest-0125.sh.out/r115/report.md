# Scry run 2026-12-28T09:15:47Z

- Cut: traffic between machines was held for 1109 ms; the machines were paused for 0 ms; the points were ready 4279 ms after the first pause.
- Settle: 12 of 20 copies had one leader and one data hash within 5000 ms (median 4251 ms, slowest 17937 ms). 13 kept the original's leader. All copies were started in 55451 ms.
- Identical start: 63 members of the original and every copy hashed their data at revision 1002; 0 with another hash, 0 with no answer.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (440 connections, 11996760 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 2.1 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 21 | hibernate | 4 | 182 | 36 | 74 | yes | true |
| 22 | pause | 4 | 161 | 2 | 75 | yes | true |
| 23 | none | 0 | 249 | 0 | 94 | yes | false |
| 24 | crash | 4 | 185 | 1 | 78 | yes | true |
| 25 | none | 0 | 268 | 0 | 102 | yes | false |
| 26 | pause | 4 | 197 | 1 | 84 | yes | true |
| 27 | crash | 4 | 179 | 5 | 70 | yes | true |
| 28 | hibernate | 4 | 154 | 0 | 58 | yes | false |

- Replay of copy 21 (hibernate, seed 4): failed again in 1 of 2 runs (copies [29 30]).
- Replay of copy 22 (pause, seed 2): failed again in 1 of 2 runs (copies [31 32]).
- Replay of copy 24 (crash, seed 3): failed again in 2 of 2 runs (copies [33 34]).
- Replay of copy 26 (pause, seed 6): failed again in 2 of 2 runs (copies [35 36]).
- Replay of copy 27 (crash, seed 7): failed again in 0 of 2 runs (copies [37 38]).- Connections through the fork: of 440 connections between machines open at the cut (over every copy), 347 carried on unbroken and 93 ended; 99 were opened anew. 495 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 13.3 s by booting a cluster (6.3 s) and writing 0 MiB into it, 4.6 s by starting a copy (median): 2.9 times faster.
- Fork or boot, until every member's data is checked equal: 13.3 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 8.0 s by starting a copy (median): 1.7 times faster.


## Which fault broke copy 21

The leader at the cut, which copies keep, was n3.

A set of faults counts as breaking it only when it breaks clearly more copies than no fault does (one-sided Fisher test against the no-fault copies, p < 0.05). A set whose count is neither clearly above nor clearly at the no-fault rate gets more copies, up to three times as many. The smallest set found is then tried on fresh copies and named only if they alone say so.

    0 of 12 broken (0 to 24%)  no fault
    9 of 12 broken (47 to 91%)  all its faults: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s, hibernate n2 at 47.3s for 8.0s, hibernate n3 at 66.0s for 8.0s
    5 of 12 broken (19 to 68%)  hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s
    5 of 18 broken (12 to 51%)  hibernate n2 at 10.0s for 8.0s
    0 of 6 broken (0 to 39%)  hibernate n2 at 28.7s for 8.0s
    6 of 12 broken (25 to 75%)  fresh copies: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s

Guilty: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s (72 copies run to find it).


Cleanup: every machine, point, disk and network this run made is removed
