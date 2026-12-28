# Scry run 2026-12-28T10:04:56Z

- Cut: traffic between machines was held for 734 ms; the machines were paused for 0 ms; the points were ready 3995 ms after the first pause.
- Settle: 6 of 6 copies had one leader and one data hash within 5000 ms (median 1093 ms, slowest 1761 ms). 6 kept the original's leader. All copies were started in 7764 ms.
- Identical start: 21 members of the original and every copy hashed their data at revision 1002; 0 with another hash, 0 with no answer.
- Cut check: in 6 of 6 copies, no machine's point had received a byte that the other end's point had not sent (132 connections, 3613782 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 6.0 GiB; the host's available memory fell by 0.7 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 7 | pause | 4 | 224 | 1 | 80 | yes | true |
| 8 | none | 0 | 323 | 0 | 102 | yes | false |
| 9 | crash | 4 | 193 | 1 | 70 | yes | true |
| 10 | hibernate | 4 | 210 | 1 | 66 | yes | true |

- Replay of copy 7 (pause, seed 2): failed again in 1 of 1 runs (copies [11]).
- Replay of copy 9 (crash, seed 3): failed again in 1 of 1 runs (copies [12]).
- Replay of copy 10 (hibernate, seed 4): failed again in 0 of 1 runs (copies [13]).- Connections through the fork: of 132 connections between machines open at the cut (over every copy), 132 carried on unbroken and 0 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 11.9 s by booting a cluster (4.6 s) and writing 0 MiB into it, 2.8 s by starting a copy (median): 4.2 times faster.
- Fork or boot, until every member's data is checked equal: 11.9 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 3.5 s by starting a copy (median): 3.4 times faster.


Cleanup: every machine, point, disk and network this run made is removed
