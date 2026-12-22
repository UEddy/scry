# Scry run 2026-12-22T21:05:35Z

- Cut: traffic between machines was held for 0 ms; the machines were paused for 611 ms; the points were ready 2919 ms after the first pause.
- Settle: 2 of 20 copies had one leader and one data hash within 5000 ms (median 10089 ms, slowest 24567 ms). 2 kept the original's leader. All copies were started in 247513 ms.
- Identical start: 0 members of the original and every copy hash their data at revision 1544: agree = false.
- Cut check: in 15 of 20 copies, no machine's point had received a byte that the other end's point had not sent (526 connections, 1370241094 bytes compared; 1218776 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 8.8 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
