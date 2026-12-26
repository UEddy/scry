# Scry run 2026-12-26T11:25:49Z

- Cut: traffic between machines was held for 555 ms; the machines were paused for 0 ms; the points were ready 2292 ms after the first pause.
- Settle: 15 of 20 copies had one leader and one data hash within 5000 ms (median 1915 ms, slowest 8802 ms). 18 kept the original's leader. All copies were started in 46204 ms.
- Identical start: 7 members of the original and every copy hashed their data at revision 1002; 0 with another hash, 19 with no answer.
- Cut check: in 19 of 19 copies, no machine's point had received a byte that the other end's point had not sent (437 connections, 9154979 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 19.0 GiB; the host's available memory fell by 1.4 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 21 | hibernate | 4 | 284 | 45 | 81 | yes | true |
| 22 | none | 0 | 360 | 0 | 102 | yes | false |
| 23 | pause | 4 | 208 | 0 | 73 | yes | false |
| 24 | crash | 4 | 257 | 1 | 83 | yes | true |
| 25 | none | 0 | 364 | 0 | 102 | yes | false |
| 26 | pause | 4 | 223 | 1 | 71 | yes | true |
| 27 | crash | 4 | 242 | 1 | 76 | yes | true |
| 28 | hibernate | 4 | 205 | 2 | 62 | yes | true |

- Replay of copy 21 (hibernate, seed 4): failed again in 1 of 2 runs (copies [29 30]).
- Replay of copy 24 (crash, seed 3): failed again in 1 of 2 runs (copies [31 32]).
- Replay of copy 26 (pause, seed 6): failed again in 2 of 2 runs (copies [33 34]).
- Replay of copy 27 (crash, seed 7): failed again in 1 of 2 runs (copies [35 36]).
- Replay of copy 28 (hibernate, seed 8): failed again in 2 of 2 runs (copies [37 38]).- Connections through the fork: of 391 connections between machines open at the cut (over every copy), 377 carried on unbroken and 14 ended; 4 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.0 s by booting a cluster (6.4 s) and writing 0 MiB into it, 3.0 s by starting a copy (median): 3.0 times faster.
- Fork or boot, until every member's data is checked equal: 9.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 4.8 s by starting a copy (median): 1.9 times faster.


## Which fault broke copy 21

The leader at the cut, which copies keep, was n1.

A set of faults counts as breaking it only when it breaks clearly more copies than no fault does (one-sided Fisher test against the no-fault copies, p < 0.1).

    0 of 12 broken (0 to 24%)  no fault
    6 of 6 broken (61 to 100%)  all its faults: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.3s for 8.0s, hibernate n2 at 46.5s for 8.0s, hibernate n3 at 64.8s for 8.0s
    5 of 6 broken (44 to 97%)  hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.3s for 8.0s
    1 of 6 broken (3 to 56%)  hibernate n2 at 10.0s for 8.0s
    5 of 6 broken (44 to 97%)  hibernate n2 at 28.3s for 8.0s

Guilty: hibernate n2 at 28.3s for 8.0s (102 copies run to find it).

On the other members:

    5 of 6 broken (44 to 97%)  hibernate n1 at 28.3s for 8.0s
    4 of 6 broken (30 to 90%)  hibernate n3 at 28.3s for 8.0s

Moved earlier and later:

    3 of 6 broken (19 to 81%)  hibernate n2 at 24.3s for 8.0s
    3 of 6 broken (19 to 81%)  hibernate n2 at 26.3s for 8.0s
    5 of 6 broken (44 to 97%)  hibernate n2 at 27.3s for 8.0s
    6 of 6 broken (61 to 100%)  hibernate n2 at 28.3s for 8.0s
    0 of 6 broken (0 to 39%)  hibernate n2 at 29.3s for 8.0s
    3 of 6 broken (19 to 81%)  hibernate n2 at 30.3s for 8.0s
    2 of 6 broken (10 to 70%)  hibernate n2 at 32.3s for 8.0s

It broke when it started between 24.3 s and 32.3 s.

Shorter:

    2 of 6 broken (10 to 70%)  hibernate n2 at 28.3s for 4.0s
    0 of 6 broken (0 to 39%)  hibernate n2 at 28.3s for 2.0s
    0 of 6 broken (0 to 39%)  hibernate n2 at 28.3s for 1.0s


Cleanup: every machine, point, disk and network this run made is removed
