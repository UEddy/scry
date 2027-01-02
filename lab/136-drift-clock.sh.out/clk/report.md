# Scry run 2027-01-02T08:35:44Z

- Cut: traffic between machines was held for 1105 ms; the machines were paused for 0 ms; the points were ready 1680 ms after the first pause.
- Settle: 12 of 12 copies had one leader and one data hash within 5000 ms (median 1092 ms, slowest 4661 ms). 12 kept the original's leader. All copies were started in 18317 ms.
- Identical start: 39 members of the original and every copy hashed their data at revision 1002; 0 with another hash, 0 with no answer.
- Cut check: in 12 of 12 copies, no machine's point had received a byte that the other end's point had not sent (276 connections, 7199136 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 12.0 GiB; the host's available memory fell by 1.3 GiB while they ran.
- Connections through the fork: of 276 connections between machines open at the cut (over every copy), 265 carried on unbroken and 11 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 11.3 s by booting a cluster (6.8 s) and writing 0 MiB into it, 4.7 s by starting a copy (median): 2.4 times faster.
- Fork or boot, until every member's data is checked equal: 11.3 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 5.4 s by starting a copy (median): 2.1 times faster.


Cleanup: every machine, point, disk and network this run made is removed
