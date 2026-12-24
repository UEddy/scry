# Scry run 2026-12-24T06:06:15Z

- Cut: traffic between machines was held for 0 ms; the machines were paused for 502 ms; the points were ready 4880 ms after the first pause.
- Settle: 11 of 20 copies had one leader and one data hash within 5000 ms (median 4998 ms, slowest 10058 ms). 13 kept the original's leader. All copies were started in 60080 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1586: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (497 connections, 1606104861 bytes compared; 220187 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.5 GiB while they ran.
- Fork or boot: reaching the state of the cut took 8.4 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 11.0 s by starting a copy (median, until it settled): 1 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
