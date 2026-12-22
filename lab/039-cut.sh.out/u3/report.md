# Scry run 2026-12-22T21:16:04Z

- Cut: traffic between machines was held for 0 ms; the machines were paused for 480 ms; the points were ready 2826 ms after the first pause.
- Settle: 2 of 20 copies had one leader and one data hash within 5000 ms (median 10943 ms, slowest 23541 ms). 8 kept the original's leader. All copies were started in 227858 ms.
- Identical start: 0 members of the original and every copy hash their data at revision 1542: agree = false.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (549 connections, 1351989589 bytes compared; 2530902 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 8.4 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
