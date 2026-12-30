# Scry run 2026-12-30T12:41:40Z

- Cut: traffic between machines was held for 941 ms; the machines were paused for 0 ms; the points were ready 3860 ms after the first pause.
- Settle: 4 of 8 copies had one leader and one data hash within 5000 ms (median 5784 ms, slowest 12590 ms). 4 kept the original's leader. All copies were started in 26203 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1620; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (192 connections, 13550024 bytes compared; 1616 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.3 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 313 | 0 | 30127 | yes | false |
- Connections through the fork: of 192 connections between machines open at the cut (over every copy), 143 carried on unbroken and 49 ended; 35 were opened anew. 667 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.4 s by booting a cluster (6.3 s) and writing 0 MiB into it, 4.9 s by starting a copy (median): 1.9 times faster.
- Fork or boot, until every member's data is checked equal: 9.4 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 10.5 s by starting a copy (median): 0.9 times faster.


Cleanup: every machine, point, disk and network this run made is removed
