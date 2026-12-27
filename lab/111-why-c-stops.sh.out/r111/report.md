# Scry run 2026-12-27T02:35:00Z

- Cut: traffic between machines was held for 1001 ms; the machines were paused for 0 ms; the points were ready 2035 ms after the first pause.
- Settle: 8 of 20 copies had one leader and one data hash within 5000 ms (median 6339 ms, slowest 17644 ms). 6 kept the original's leader. All copies were started in 49369 ms.
- Identical start: 63 members of the original and every copy hashed their data at revision 1002; 0 with another hash, 0 with no answer.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (440 connections, 9657700 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 2.3 GiB while they ran.
- Connections through the fork: of 440 connections between machines open at the cut (over every copy), 260 carried on unbroken and 180 ended; 199 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 11.8 s by booting a cluster (7.7 s) and writing 0 MiB into it, 8.3 s by starting a copy (median): 1.4 times faster.
- Fork or boot, until every member's data is checked equal: 11.8 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 9.8 s by starting a copy (median): 1.2 times faster.


Cleanup: 
