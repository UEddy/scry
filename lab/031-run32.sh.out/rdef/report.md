# Scry run 2026-12-21T23:08:43Z

- Cut: the whole cluster was held still for 310 ms; the points were ready after 2527 ms.
- Settle: 19 of 20 copies had one leader and one data hash within 5000 ms (median 2953 ms, slowest 8002 ms). 9 kept the original's leader. All copies were started in 30163 ms.
- Identical start: 63 members of the original and every copy hash their data at revision 1015: agree = true.
- Memory: the copies' machines were given 20.0 GiB; the host's available memory fell by 2.3 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
