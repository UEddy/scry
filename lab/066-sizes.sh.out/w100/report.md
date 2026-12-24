# Scry run 2026-12-24T06:51:52Z

- Cut: traffic between machines was held for 11548 ms; the machines were paused for 11095 ms; the points were ready 11015 ms after the first pause.
- Settle: 4 of 4 copies had one leader and one data hash within 5000 ms (median 1335 ms, slowest 1748 ms). 4 kept the original's leader. All copies were started in 7457 ms.
- Identical start: 15 members of the original and every copy hash their data at revision 7402: agree = true.
- Cut check: in 4 of 4 copies, no machine's point had received a byte that the other end's point had not sent (88 connections, 1168510768 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 16.0 GiB; the host's available memory fell by 0.5 GiB while they ran.
- Connections through the fork: of 88 connections between machines open at the cut (over every copy), 88 carried on unbroken and 0 ended; 0 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 29.1 s by booting a cluster (3.6 s) and writing 100 MiB into it, 2.2 s by starting a copy (median): 13.0 times faster.
- Fork or boot, until every member's data is checked equal: 29.1 s by booting and filling a cluster (22.4 s of it writing 100 MiB), 3.4 s by starting a copy (median): 8.6 times faster.


Cleanup: every machine, point, disk and network this run made is removed
