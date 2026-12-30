# Scry run 2026-12-30T12:46:53Z

- Cut: traffic between machines was held for 1217 ms; the machines were paused for 0 ms; the points were ready 3095 ms after the first pause.
- Settle: 5 of 8 copies had one leader and one data hash within 5000 ms (median 3316 ms, slowest 16256 ms). 4 kept the original's leader. All copies were started in 30666 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1669; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 13064792 bytes compared; 1128 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.3 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 314 | 0 | 30776 | yes | false |
- Connections through the fork: of 184 connections between machines open at the cut (over every copy), 143 carried on unbroken and 41 ended; 35 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 10.8 s by booting a cluster (8.2 s) and writing 0 MiB into it, 7.8 s by starting a copy (median): 1.4 times faster.
- Fork or boot, until every member's data is checked equal: 10.8 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 9.9 s by starting a copy (median): 1.1 times faster.


Cleanup: every machine, point, disk and network this run made is removed
