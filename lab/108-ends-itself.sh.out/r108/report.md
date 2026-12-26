# Scry run 2026-12-26T18:18:36Z

- Cut: traffic between machines was held for 585 ms; the machines were paused for 0 ms; the points were ready 2455 ms after the first pause.
- Settle: 6 of 6 copies had one leader and one data hash within 5000 ms (median 397 ms, slowest 412 ms). 6 kept the original's leader. All copies were started in 4613 ms.
- Identical start: 21 members of the original and every copy hashed their data at revision 1002; 0 with another hash, 0 with no answer.
- Cut check: in 6 of 6 copies, no machine's point had received a byte that the other end's point had not sent (138 connections, 3577122 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 6.0 GiB; the host's available memory fell by 0.6 GiB while they ran.
- Connections through the fork: of 138 connections between machines open at the cut (over every copy), 138 carried on unbroken and 0 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 6.8 s by booting a cluster (4.0 s) and writing 0 MiB into it, 1.9 s by starting a copy (median): 3.7 times faster.
- Fork or boot, until every member's data is checked equal: 6.8 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 2.1 s by starting a copy (median): 3.2 times faster.


Cleanup: every machine, point, disk and network this run made is removed
