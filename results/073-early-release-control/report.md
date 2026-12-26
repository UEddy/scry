# Scry run 2026-12-24T13:35:35Z

- Cut: traffic between machines was held for 284 ms; the machines were paused for 0 ms; the points were ready 3854 ms after the first pause.
- Settle: 7 of 20 copies had one leader and one data hash within 5000 ms (median 8107 ms, slowest 20174 ms). 15 kept the original's leader. All copies were started in 66042 ms.
- Identical start: 60 members of the original and every copy hash their data at revision 1483: agree = false.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (480 connections, 1127006980 bytes compared; 2600 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.5 GiB while they ran.
- Connections through the fork: of 480 connections between machines open at the cut (over every copy), 407 carried on unbroken and 73 ended; 65 were opened anew. 346 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 10.6 s by booting a cluster (7.4 s) and writing 0 MiB into it, 5.4 s by starting a copy (median): 2.0 times faster.
- Fork or boot, until every member's data is checked equal: 10.6 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 12.5 s by starting a copy (median): 0.8 times faster.


Cleanup: every machine, point, disk and network this run made is removed
