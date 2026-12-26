# Scry run 2026-12-24T13:31:55Z

- Cut: traffic between machines was held for 923 ms; the machines were paused for 0 ms; the points were ready 4028 ms after the first pause.
- Settle: 7 of 20 copies had one leader and one data hash within 5000 ms (median 8521 ms, slowest 17811 ms). 11 kept the original's leader. All copies were started in 77430 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1422: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (500 connections, 1003991220 bytes compared; 2600 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.6 GiB while they ran.
- Connections through the fork: of 500 connections between machines open at the cut (over every copy), 407 carried on unbroken and 93 ended; 60 were opened anew. 120504 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.4 s by booting a cluster (6.2 s) and writing 0 MiB into it, 6.4 s by starting a copy (median): 1.5 times faster.
- Fork or boot, until every member's data is checked equal: 9.4 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 13.7 s by starting a copy (median): 0.7 times faster.


Cleanup: every machine, point, disk and network this run made is removed
