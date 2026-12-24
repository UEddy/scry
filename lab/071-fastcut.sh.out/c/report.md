# Scry run 2026-12-24T07:41:43Z

- Cut: traffic between machines was held for 4222 ms; the machines were paused for 3709 ms; the points were ready 3680 ms after the first pause.
- Settle: 4 of 20 copies had one leader and one data hash within 5000 ms (median 7625 ms, slowest 20996 ms). 7 kept the original's leader. All copies were started in 73567 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1317: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (480 connections, 753560140 bytes compared; 2600 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.5 GiB while they ran.
- Connections through the fork: of 480 connections between machines open at the cut (over every copy), 346 carried on unbroken and 134 ended; 133 were opened anew. 28457 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.4 s by booting a cluster (3.7 s) and writing 0 MiB into it, 7.8 s by starting a copy (median): 1.2 times faster.
- Fork or boot, until every member's data is checked equal: 9.4 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 13.0 s by starting a copy (median): 0.7 times faster.


Cleanup: every machine, point, disk and network this run made is removed
