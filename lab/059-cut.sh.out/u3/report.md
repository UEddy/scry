# Scry run 2026-12-24T06:10:08Z

- Cut: traffic between machines was held for 0 ms; the machines were paused for 745 ms; the points were ready 4783 ms after the first pause.
- Settle: 9 of 20 copies had one leader and one data hash within 5000 ms (median 6817 ms, slowest 13937 ms). 12 kept the original's leader. All copies were started in 63005 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1606: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (479 connections, 1448587588 bytes compared; 20937 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.9 GiB while they ran.
- Fork or boot: reaching the state of the cut took 8.7 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 12.6 s by starting a copy (median, until it settled): 1 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
