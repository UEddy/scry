# Scry run 2026-12-30T12:08:55Z

- Cut: traffic between machines was held for 1031 ms; the machines were paused for 0 ms; the points were ready 3218 ms after the first pause.
- Settle: 8 of 8 copies had one leader and one data hash within 5000 ms (median 1786 ms, slowest 3690 ms). 4 kept the original's leader. All copies were started in 17252 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1571; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 13569880 bytes compared; 1040 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.1 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 312 | 0 | 25581 | yes | false |
- Connections through the fork: of 184 connections between machines open at the cut (over every copy), 138 carried on unbroken and 46 ended; 49 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.0 s by booting a cluster (5.8 s) and writing 0 MiB into it, 7.0 s by starting a copy (median): 1.3 times faster.
- Fork or boot, until every member's data is checked equal: 9.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 8.3 s by starting a copy (median): 1.1 times faster.


Cleanup: every machine, point, disk and network this run made is removed
