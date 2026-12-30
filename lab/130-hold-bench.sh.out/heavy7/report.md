# Scry run 2026-12-30T12:21:18Z

- Cut: traffic between machines was held for 1264 ms; the machines were paused for 0 ms; the points were ready 2940 ms after the first pause.
- Settle: 2 of 8 copies had one leader and one data hash within 5000 ms (median 11571 ms, slowest 12588 ms). 2 kept the original's leader. All copies were started in 33944 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1648; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (208 connections, 12712056 bytes compared; 4440 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.5 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 239 | 0 | 26691 | yes | false |
- Connections through the fork: of 208 connections between machines open at the cut (over every copy), 138 carried on unbroken and 70 ended; 41 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 10.1 s by booting a cluster (7.4 s) and writing 0 MiB into it, 4.9 s by starting a copy (median): 2.1 times faster.
- Fork or boot, until every member's data is checked equal: 10.1 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 15.7 s by starting a copy (median): 0.6 times faster.


Cleanup: every machine, point, disk and network this run made is removed
