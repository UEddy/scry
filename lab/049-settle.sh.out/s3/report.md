# Scry run 2026-12-23T01:37:55Z

- Cut: traffic between machines was held for 2260 ms; the machines were paused for 1801 ms; the points were ready 1761 ms after the first pause.
- Settle: 8 of 8 copies had one leader and one data hash within 5000 ms (median 793 ms, slowest 1315 ms). 8 kept the original's leader. All copies were started in 11587 ms.
- Identical start: 27 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 3852792 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 0.7 GiB while they ran.
- Fork or boot: reaching the state of the cut took 10.3 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 2.7 s by starting a copy (median, until it settled): 4 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
