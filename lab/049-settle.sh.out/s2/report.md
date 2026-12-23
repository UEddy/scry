# Scry run 2026-12-23T01:36:46Z

- Cut: traffic between machines was held for 0 ms; the machines were paused for 339 ms; the points were ready 1634 ms after the first pause.
- Settle: 13 of 20 copies had one leader and one data hash within 5000 ms (median 3914 ms, slowest 19547 ms). 6 kept the original's leader. All copies were started in 45308 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (453 connections, 9662694 bytes compared; 23155 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 2.3 GiB while they ran.
- Fork or boot: reaching the state of the cut took 10.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 8.0 s by starting a copy (median, until it settled): 1 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
