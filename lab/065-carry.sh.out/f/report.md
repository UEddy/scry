# Scry run 2026-12-24T06:49:03Z

- Cut: traffic between machines was held for 4204 ms; the machines were paused for 3827 ms; the points were ready 3764 ms after the first pause.
- Settle: 4 of 4 copies had one leader and one data hash within 5000 ms (median 637 ms, slowest 783 ms). 4 kept the original's leader. All copies were started in 4466 ms.
- Identical start: 15 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 4 of 4 copies, no machine's point had received a byte that the other end's point had not sent (96 connections, 1929992 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 4.0 GiB; the host's available memory fell by 0.4 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 5 | crash | 4 | 212 | 0 | 63 | yes | false |
| 6 | isolate | 4 | 132 | 1 | 62 | yes | true |
| 7 | crash | 4 | 160 | 0 | 68 | yes | false |
| 8 | none | 0 | 279 | 1 | 101 | yes | true |
| 9 | none | 0 | 296 | 0 | 102 | yes | false |
| 10 | pause | 4 | 197 | 1 | 61 | yes | true |
| 11 | pause | 4 | 211 | 2 | 87 | yes | true |
| 12 | kill | 4 | 182 | 2 | 70 | yes | true |
- Connections through the fork: of 96 connections between machines open at the cut (over every copy), 90 carried on unbroken and 6 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 6.5 s by booting a cluster (3.5 s) and writing 0 MiB into it, 3.8 s by starting a copy (median): 1.7 times faster.
- Fork or boot, until every member's data is checked equal: 6.5 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 4.2 s by starting a copy (median): 1.6 times faster.


Cleanup: every machine, point, disk and network this run made is removed
