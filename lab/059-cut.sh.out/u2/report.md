# Scry run 2026-12-24T06:07:52Z

- Cut: traffic between machines was held for 0 ms; the machines were paused for 1121 ms; the points were ready 5262 ms after the first pause.
- Settle: 0 of 20 copies had one leader and one data hash within 5000 ms (median 13994 ms, slowest 18983 ms). 13 kept the original's leader. All copies were started in 96912 ms.
- Identical start: 60 members of the original and every copy hash their data at revision 1681: agree = true.
- Cut check: in 19 of 19 copies, no machine's point had received a byte that the other end's point had not sent (475 connections, 1679390784 bytes compared; 1275748 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 19.0 GiB; the host's available memory fell by 6.4 GiB while they ran.
- Fork or boot: reaching the state of the cut took 8.5 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 18.6 s by starting a copy (median, until it settled): 0 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
