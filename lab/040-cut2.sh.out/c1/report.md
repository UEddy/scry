# Scry run 2026-12-22T23:28:13Z

- Cut: traffic between machines was held for 2077 ms; the machines were paused for 1710 ms; the points were ready 1680 ms after the first pause.
- Settle: 11 of 20 copies had one leader and one data hash within 5000 ms (median 4517 ms, slowest 16061 ms). 16 kept the original's leader. All copies were started in 50343 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (440 connections, 11928940 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 2.5 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
