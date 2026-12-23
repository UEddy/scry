# Scry run 2026-12-23T01:35:38Z

- Cut: traffic between machines was held for 2093 ms; the machines were paused for 1666 ms; the points were ready 1630 ms after the first pause.
- Settle: 15 of 20 copies had one leader and one data hash within 5000 ms (median 2506 ms, slowest 10895 ms). 12 kept the original's leader. All copies were started in 43331 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (460 connections, 9662100 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 2.2 GiB while they ran.
- Fork or boot: reaching the state of the cut took 10.5 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 6.4 s by starting a copy (median, until it settled): 2 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
