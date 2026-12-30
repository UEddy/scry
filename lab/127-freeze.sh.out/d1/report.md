# Scry run 2026-12-30T09:19:41Z

- Cut: traffic between machines was held for 471 ms; the machines were paused for 0 ms; the points were ready 2879 ms after the first pause.
- Settle: 7 of 8 copies had one leader and one data hash within 5000 ms (median 1284 ms, slowest 2201 ms). 7 kept the original's leader. All copies were started in 8338 ms.
- Identical start: 24 members of the original and every copy hashed their data at revision 1050; 0 with another hash, 0 with no answer.
- Cut check: in 7 of 7 copies, no machine's point had received a byte that the other end's point had not sent (161 connections, 4695670 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 7.0 GiB; the host's available memory fell by 0.8 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | pause | 4 | 255 | 0 | 2861 | yes | false |
| 10 | pause | 4 | 225 | 18 | 2731 | yes | true |
| 11 | pause | 4 | 229 | 20 | 2554 | yes | true |
| 12 | pause | 4 | 273 | 0 | 3319 | yes | false |
- Connections through the fork: of 161 connections between machines open at the cut (over every copy), 160 carried on unbroken and 1 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 8.3 s by booting a cluster (5.5 s) and writing 0 MiB into it, 2.3 s by starting a copy (median): 3.6 times faster.
- Fork or boot, until every member's data is checked equal: 8.3 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 3.2 s by starting a copy (median): 2.6 times faster.


Cleanup: every machine, point, disk and network this run made is removed
