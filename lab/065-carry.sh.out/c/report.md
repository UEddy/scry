# Scry run 2026-12-24T06:48:00Z

- Cut: traffic between machines was held for 5767 ms; the machines were paused for 5270 ms; the points were ready 5239 ms after the first pause.
- Settle: 8 of 12 copies had one leader and one data hash within 5000 ms (median 2823 ms, slowest 16635 ms). 9 kept the original's leader. All copies were started in 34323 ms.
- Identical start: 39 members of the original and every copy hash their data at revision 1445: agree = true.
- Cut check: in 12 of 12 copies, no machine's point had received a byte that the other end's point had not sent (336 connections, 630710808 bytes compared; 780 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 12.0 GiB; the host's available memory fell by 3.0 GiB while they ran.
- Connections through the fork: of 336 connections between machines open at the cut (over every copy), 241 carried on unbroken and 95 ended; 44 were opened anew. 21169 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 7.9 s by booting a cluster (4.4 s) and writing 0 MiB into it, 5.4 s by starting a copy (median): 1.5 times faster.
- Fork or boot, until every member's data is checked equal: 7.9 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 7.5 s by starting a copy (median): 1.1 times faster.


Cleanup: every machine, point, disk and network this run made is removed
