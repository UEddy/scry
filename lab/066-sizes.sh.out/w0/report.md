# Scry run 2026-12-24T06:51:29Z

- Cut: traffic between machines was held for 4081 ms; the machines were paused for 3683 ms; the points were ready 3645 ms after the first pause.
- Settle: 4 of 4 copies had one leader and one data hash within 5000 ms (median 841 ms, slowest 918 ms). 4 kept the original's leader. All copies were started in 5530 ms.
- Identical start: 15 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 4 of 4 copies, no machine's point had received a byte that the other end's point had not sent (96 connections, 2386124 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 16.0 GiB; the host's available memory fell by 0.4 GiB while they ran.
- Connections through the fork: of 96 connections between machines open at the cut (over every copy), 96 carried on unbroken and 0 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 8.0 s by booting a cluster (5.0 s) and writing 0 MiB into it, 2.4 s by starting a copy (median): 3.4 times faster.
- Fork or boot, until every member's data is checked equal: 8.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 2.6 s by starting a copy (median): 3.0 times faster.


Cleanup: every machine, point, disk and network this run made is removed
