# Scry run 2026-12-22T20:55:39Z

- Cut: traffic between machines was held for 0 ms; the machines were paused for 590 ms; the points were ready 2965 ms after the first pause.
- Settle: 3 of 20 copies had one leader and one data hash within 5000 ms (median 13582 ms, slowest 23176 ms). 7 kept the original's leader. All copies were started in 210139 ms.
- Identical start: 0 members of the original and every copy hash their data at revision 1534: agree = false.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (533 connections, 1353715943 bytes compared; 183155 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 8.1 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
