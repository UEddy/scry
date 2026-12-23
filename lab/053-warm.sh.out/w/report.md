# Scry run 2026-12-23T02:05:35Z

- Cut: traffic between machines was held for 10717 ms; the machines were paused for 9978 ms; the points were ready 9950 ms after the first pause.
- Settle: 0 of 8 copies had one leader and one data hash within 5000 ms (median 9255 ms, slowest 9917 ms). 8 kept the original's leader. All copies were started in 45180 ms.
- Identical start: 26 members of the original and every copy hash their data at revision 7404: agree = false.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (176 connections, 2336580592 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 16.0 GiB; the host's available memory fell by 2.5 GiB while they ran.
- Fork or boot: reaching the state of the cut took 27.5 s by booting and filling a cluster (18.6 s of it writing 100 MiB), and 11.6 s by starting a copy (median, until it settled): 2 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
