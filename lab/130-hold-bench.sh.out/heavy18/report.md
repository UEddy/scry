# Scry run 2026-12-30T12:49:31Z

- Cut: traffic between machines was held for 1296 ms; the machines were paused for 0 ms; the points were ready 3115 ms after the first pause.
- Settle: 3 of 8 copies had one leader and one data hash within 5000 ms (median 7919 ms, slowest 8659 ms). 2 kept the original's leader. All copies were started in 25134 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1683; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (200 connections, 13172552 bytes compared; 1040 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.1 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 296 | 1 | 30271 | yes | true |
- Connections through the fork: of 200 connections between machines open at the cut (over every copy), 141 carried on unbroken and 59 ended; 41 were opened anew. 201 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 10.0 s by booting a cluster (7.4 s) and writing 0 MiB into it, 8.0 s by starting a copy (median): 1.2 times faster.
- Fork or boot, until every member's data is checked equal: 10.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 12.5 s by starting a copy (median): 0.8 times faster.


Cleanup: every machine, point, disk and network this run made is removed
