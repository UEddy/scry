# Scry run 2026-12-26T19:22:08Z

- Cut: traffic between machines was held for 647 ms; the machines were paused for 0 ms; the points were ready 2603 ms after the first pause.
- Settle: 12 of 20 copies had one leader and one data hash within 5000 ms (median 647 ms, slowest 18690 ms). 12 kept the original's leader. All copies were started in 48416 ms.
- Identical start: 6 members of the original and every copy hashed their data at revision 1002; 0 with another hash, 21 with no answer.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (480 connections, 9629960 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 1.3 GiB while they ran.
- Connections through the fork: of 336 connections between machines open at the cut (over every copy), 313 carried on unbroken and 23 ended; 16 were opened anew. 200 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 7.3 s by booting a cluster (4.9 s) and writing 0 MiB into it, 2.3 s by starting a copy (median): 3.1 times faster.
- Fork or boot, until every member's data is checked equal: 7.3 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 2.6 s by starting a copy (median): 2.9 times faster.


Cleanup: 
