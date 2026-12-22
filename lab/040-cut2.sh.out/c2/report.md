# Scry run 2026-12-22T23:29:42Z

- Cut: traffic between machines was held for 2759 ms; the machines were paused for 2347 ms; the points were ready 2316 ms after the first pause.
- Settle: 3 of 20 copies had one leader and one data hash within 5000 ms (median 10958 ms, slowest 29732 ms). 9 kept the original's leader. All copies were started in 95044 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1475: agree = true.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (520 connections, 1123210480 bytes compared; 5200 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 4.1 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
