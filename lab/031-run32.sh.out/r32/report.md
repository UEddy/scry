# Scry run 2026-12-21T23:07:35Z

- Cut: the whole cluster was held still for 328 ms; the points were ready after 2522 ms.
- Settle: 31 of 32 copies had one leader and one data hash within 5000 ms (median 1865 ms, slowest 5331 ms). 32 kept the original's leader. All copies were started in 36770 ms.
- Identical start: 99 members of the original and every copy hash their data at revision 1002: agree = true.
- Memory: the copies' machines were given 32.0 GiB; the host's available memory fell by 3.0 GiB while they ran.


Cleanup: every machine, point, disk and network this run made is removed
