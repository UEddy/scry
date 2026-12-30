# Scry run 2026-12-30T09:26:13Z

- Cut: traffic between machines was held for 549 ms; the machines were paused for 0 ms; the points were ready 1735 ms after the first pause.
- Settle: 8 of 8 copies had one leader and one data hash within 5000 ms (median 1404 ms, slowest 2426 ms). 8 kept the original's leader. All copies were started in 10812 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1050; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (176 connections, 4453176 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.0 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | pause | 4 | 277 | 1 | 2971 | yes | true |
| 10 | pause | 4 | 209 | 1 | 2612 | yes | true |
| 11 | pause | 4 | 238 | 1 | 2986 | yes | true |
| 12 | pause | 4 | 213 | 3 | 3042 | yes | true |
- Connections through the fork: of 176 connections between machines open at the cut (over every copy), 173 carried on unbroken and 3 ended; 3 were opened anew. 128 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 10.0 s by booting a cluster (7.7 s) and writing 0 MiB into it, 4.7 s by starting a copy (median): 2.1 times faster.
- Fork or boot, until every member's data is checked equal: 10.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 6.2 s by starting a copy (median): 1.6 times faster.


Cleanup: every machine, point, disk and network this run made is removed
