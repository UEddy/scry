# Scry run 2026-12-22T20:44:11Z

- Cut: traffic between machines was held for 2076 ms; the machines were paused for 1723 ms; the points were ready 1688 ms after the first pause.
- Settle: 11 of 20 copies had one leader and one data hash within 5000 ms (median 4147 ms, slowest 14446 ms). 6 kept the original's leader. All copies were started in 57354 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (460 connections, 11968240 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 2.4 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
