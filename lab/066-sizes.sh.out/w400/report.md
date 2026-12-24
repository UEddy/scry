# Scry run 2026-12-24T06:52:47Z

- Cut: traffic between machines was held for 21037 ms; the machines were paused for 19563 ms; the points were ready 19505 ms after the first pause.
- Settle: 0 of 4 copies had one leader and one data hash within 5000 ms (median 0 ms, slowest 0 ms). 0 kept the original's leader. All copies were started in 83335 ms.
- Identical start: 12 members of the original and every copy hash their data at revision 26603: agree = false.
- Cut check: in 4 of 4 copies, no machine's point had received a byte that the other end's point had not sent (88 connections, 4243708780 bytes compared; 248 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 16.0 GiB; the host's available memory fell by 1.8 GiB while they ran.
- Connections through the fork: of 88 connections between machines open at the cut (over every copy), 48 carried on unbroken and 40 ended; 40 were opened anew. 195 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 89.6 s by booting a cluster (4.7 s) and writing 400 MiB into it, 40.4 s by starting a copy (median): 2.2 times faster.
- Fork or boot, until every member's data is checked equal: 89.6 s by booting and filling a cluster (82.2 s of it writing 400 MiB), 43.5 s by starting a copy (median): 2.1 times faster.


Cleanup: every machine, point, disk and network this run made is removed
