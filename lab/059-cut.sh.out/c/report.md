# Scry run 2026-12-24T06:04:34Z

- Cut: traffic between machines was held for 6203 ms; the machines were paused for 5829 ms; the points were ready 5729 ms after the first pause.
- Settle: 8 of 20 copies had one leader and one data hash within 5000 ms (median 5578 ms, slowest 15763 ms). 11 kept the original's leader. All copies were started in 61201 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1586: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (500 connections, 1369736940 bytes compared; 4780 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.9 GiB while they ran.
- Fork or boot: reaching the state of the cut took 10.0 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 10.2 s by starting a copy (median, until it settled): 1 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
