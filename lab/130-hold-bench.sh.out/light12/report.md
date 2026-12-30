# Scry run 2026-12-30T13:23:31Z

- Cut: traffic between machines was held for 1523 ms; the machines were paused for 0 ms; the points were ready 2856 ms after the first pause.
- Settle: 7 of 8 copies had one leader and one data hash within 5000 ms (median 1284 ms, slowest 21072 ms). 7 kept the original's leader. All copies were started in 25286 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1049; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (208 connections, 5429296 bytes compared; 4488 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.2 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 364 | 0 | 3691 | yes | false |
- Connections through the fork: of 208 connections between machines open at the cut (over every copy), 158 carried on unbroken and 50 ended; 21 were opened anew. 708 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.9 s by booting a cluster (6.9 s) and writing 0 MiB into it, 3.9 s by starting a copy (median): 2.5 times faster.
- Fork or boot, until every member's data is checked equal: 9.9 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 5.3 s by starting a copy (median): 1.9 times faster.


Cleanup: every machine, point, disk and network this run made is removed
