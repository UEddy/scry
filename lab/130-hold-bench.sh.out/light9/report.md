# Scry run 2026-12-30T13:16:15Z

- Cut: traffic between machines was held for 1152 ms; the machines were paused for 0 ms; the points were ready 2881 ms after the first pause.
- Settle: 3 of 8 copies had one leader and one data hash within 5000 ms (median 10343 ms, slowest 11100 ms). 3 kept the original's leader. All copies were started in 25940 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1050; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (200 connections, 5375368 bytes compared; 1040 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.1 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 336 | 1 | 3327 | yes | true |
- Connections through the fork: of 200 connections between machines open at the cut (over every copy), 132 carried on unbroken and 68 ended; 45 were opened anew. 50 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 10.0 s by booting a cluster (6.9 s) and writing 0 MiB into it, 12.2 s by starting a copy (median): 0.8 times faster.
- Fork or boot, until every member's data is checked equal: 10.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 12.4 s by starting a copy (median): 0.8 times faster.


Cleanup: every machine, point, disk and network this run made is removed
