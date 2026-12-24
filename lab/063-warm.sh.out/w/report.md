# Scry run 2026-12-24T06:39:57Z

- Cut: traffic between machines was held for 8863 ms; the machines were paused for 8215 ms; the points were ready 8179 ms after the first pause.
- Settle: 8 of 8 copies had one leader and one data hash within 5000 ms (median 2930 ms, slowest 3654 ms). 8 kept the original's leader. All copies were started in 21569 ms.
- Identical start: 27 members of the original and every copy hash their data at revision 7403: agree = true.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (176 connections, 2336862608 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 16.0 GiB; the host's available memory fell by 1.7 GiB while they ran.
- Fork or boot: reaching the state of the cut took 27.1 s by booting and filling a cluster (18.2 s of it writing 100 MiB), and 5.3 s by starting a copy (median, until it settled): 5 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
