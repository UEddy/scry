# Scry run 2026-12-30T12:13:41Z

- Cut: traffic between machines was held for 1216 ms; the machines were paused for 0 ms; the points were ready 3042 ms after the first pause.
- Settle: 3 of 8 copies had one leader and one data hash within 5000 ms (median 6111 ms, slowest 17235 ms). 3 kept the original's leader. All copies were started in 27984 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1625; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (192 connections, 13729256 bytes compared; 1616 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.0 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 312 | 0 | 30695 | yes | false |
- Connections through the fork: of 192 connections between machines open at the cut (over every copy), 160 carried on unbroken and 32 ended; 20 were opened anew. 1064 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.6 s by booting a cluster (6.4 s) and writing 0 MiB into it, 9.4 s by starting a copy (median): 1.0 times faster.
- Fork or boot, until every member's data is checked equal: 9.6 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 10.6 s by starting a copy (median): 0.9 times faster.


Cleanup: every machine, point, disk and network this run made is removed
