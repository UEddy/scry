# Scry run 2027-01-02T08:02:28Z

- Cut: traffic between machines was held for 978 ms; the machines were paused for 0 ms; the points were ready 3021 ms after the first pause.
- Settle: 0 of 8 copies had one leader and one data hash within 5000 ms (median 9811 ms, slowest 11816 ms). 1 kept the original's leader. All copies were started in 31994 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1657; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (192 connections, 12808856 bytes compared; 1440 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.4 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 298 | 1 | 27216 | yes | true |
- Connections through the fork: of 192 connections between machines open at the cut (over every copy), 133 carried on unbroken and 59 ended; 45 were opened anew. 100 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.2 s by booting a cluster (6.5 s) and writing 0 MiB into it, 4.6 s by starting a copy (median): 2.0 times faster.
- Fork or boot, until every member's data is checked equal: 9.2 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 12.0 s by starting a copy (median): 0.8 times faster.


Cleanup: every machine, point, disk and network this run made is removed
