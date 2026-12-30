# Scry run 2026-12-30T12:36:39Z

- Cut: traffic between machines was held for 1137 ms; the machines were paused for 0 ms; the points were ready 3037 ms after the first pause.
- Settle: 5 of 8 copies had one leader and one data hash within 5000 ms (median 3287 ms, slowest 5714 ms). 6 kept the original's leader. All copies were started in 20266 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1661; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (192 connections, 12899784 bytes compared; 1792 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.2 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 312 | 0 | 30027 | yes | false |
- Connections through the fork: of 192 connections between machines open at the cut (over every copy), 154 carried on unbroken and 38 ended; 23 were opened anew. 1305 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 8.6 s by booting a cluster (5.9 s) and writing 0 MiB into it, 4.7 s by starting a copy (median): 1.8 times faster.
- Fork or boot, until every member's data is checked equal: 8.6 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 9.4 s by starting a copy (median): 0.9 times faster.


Cleanup: every machine, point, disk and network this run made is removed
