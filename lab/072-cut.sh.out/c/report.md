# Scry run 2026-12-24T07:54:02Z

- Cut: traffic between machines was held for 4342 ms; the machines were paused for 3829 ms; the points were ready 3807 ms after the first pause.
- Settle: 4 of 20 copies had one leader and one data hash within 5000 ms (median 7457 ms, slowest 25969 ms). 5 kept the original's leader. All copies were started in 78244 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1363: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (480 connections, 1009132060 bytes compared; 3020 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.5 GiB while they ran.
- Connections through the fork: of 480 connections between machines open at the cut (over every copy), 329 carried on unbroken and 151 ended; 151 were opened anew. 76969 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.1 s by booting a cluster (3.7 s) and writing 0 MiB into it, 8.5 s by starting a copy (median): 1.1 times faster.
- Fork or boot, until every member's data is checked equal: 9.1 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 12.7 s by starting a copy (median): 0.7 times faster.


Cleanup: every machine, point, disk and network this run made is removed
