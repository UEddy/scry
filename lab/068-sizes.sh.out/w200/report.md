# Scry run 2026-12-24T07:10:00Z

- Cut: traffic between machines was held for 19481 ms; the machines were paused for 19015 ms; the points were ready 18955 ms after the first pause.
- Settle: 3 of 3 copies had one leader and one data hash within 5000 ms (median 2772 ms, slowest 3255 ms). 3 kept the original's leader. All copies were started in 12330 ms.
- Identical start: 12 members of the original and every copy hash their data at revision 13802: agree = true.
- Cut check: in 3 of 3 copies, no machine's point had received a byte that the other end's point had not sent (66 connections, 1750955097 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 12.0 GiB; the host's available memory fell by 0.5 GiB while they ran.
- Connections through the fork: of 66 connections between machines open at the cut (over every copy), 66 carried on unbroken and 0 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 55.8 s by booting a cluster (7.2 s) and writing 200 MiB into it, 0.9 s by starting a copy (median): 59.7 times faster.
- Fork or boot, until every member's data is checked equal: 55.8 s by booting and filling a cluster (44.5 s of it writing 200 MiB), 4.0 s by starting a copy (median): 13.8 times faster.


Cleanup: every machine, point, disk and network this run made is removed
