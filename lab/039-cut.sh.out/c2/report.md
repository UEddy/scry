# Scry run 2026-12-22T20:45:35Z

- Cut: traffic between machines was held for 3225 ms; the machines were paused for 2591 ms; the points were ready 2557 ms after the first pause.
- Settle: 1 of 20 copies had one leader and one data hash within 5000 ms (median 9953 ms, slowest 19863 ms). 2 kept the original's leader. All copies were started in 215095 ms.
- Identical start: 0 members of the original and every copy hash their data at revision 1517: agree = false.
- Cut check: in 20 of 20 copies, no machine's point had received a byte that the other end's point had not sent (540 connections, 1306148940 bytes compared; 5200 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 8.0 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
