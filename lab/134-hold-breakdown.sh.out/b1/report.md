# Scry run 2027-01-02T07:52:00Z

- Cut: traffic between machines was held for 1422 ms; the machines were paused for 0 ms; the points were ready 4615 ms after the first pause.
- Settle: 3 of 8 copies had one leader and one data hash within 5000 ms (median 8294 ms, slowest 11679 ms). 3 kept the original's leader. All copies were started in 24724 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1541; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 13152864 bytes compared; 1128 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.2 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 289 | 1 | 28399 | yes | true |
- Connections through the fork: of 184 connections between machines open at the cut (over every copy), 139 carried on unbroken and 45 ended; 41 were opened anew. 144 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 8.9 s by booting a cluster (5.5 s) and writing 0 MiB into it, 9.1 s by starting a copy (median): 1.0 times faster.
- Fork or boot, until every member's data is checked equal: 8.9 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 11.6 s by starting a copy (median): 0.8 times faster.


Cleanup: every machine, point, disk and network this run made is removed
