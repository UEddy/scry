# Scry run 2026-12-23T06:10:45Z

- Cut: traffic between machines was held for 2220 ms; the machines were paused for 1774 ms; the points were ready 1734 ms after the first pause.
- Settle: 2 of 2 copies had one leader and one data hash within 5000 ms (median 195 ms, slowest 195 ms). 2 kept the original's leader. All copies were started in 1907 ms.
- Identical start: 9 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 2 of 2 copies, no machine's point had received a byte that the other end's point had not sent (46 connections, 1193062 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 2.0 GiB; the host's available memory fell by 0.2 GiB while they ran.
- Fork or boot: reaching the state of the cut took 10.4 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 1.9 s by starting a copy (median, until it settled): 6 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
