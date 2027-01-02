# Scry run 2027-01-02T07:57:18Z

- Cut: traffic between machines was held for 1173 ms; the machines were paused for 0 ms; the points were ready 3086 ms after the first pause.
- Settle: 6 of 8 copies had one leader and one data hash within 5000 ms (median 4594 ms, slowest 11923 ms). 6 kept the original's leader. All copies were started in 23921 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1587; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 13973864 bytes compared; 1608 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.3 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 319 | 0 | 27168 | yes | false |
- Connections through the fork: of 184 connections between machines open at the cut (over every copy), 158 carried on unbroken and 26 ended; 22 were opened anew. 1074 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 8.5 s by booting a cluster (5.3 s) and writing 0 MiB into it, 5.4 s by starting a copy (median): 1.6 times faster.
- Fork or boot, until every member's data is checked equal: 8.5 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 8.5 s by starting a copy (median): 1.0 times faster.


Cleanup: every machine, point, disk and network this run made is removed
