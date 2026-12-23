# Scry run 2026-12-23T06:43:57Z

- Cut: traffic between machines was held for 2396 ms; the machines were paused for 2127 ms; the points were ready 2100 ms after the first pause.
- Settle: 8 of 8 copies had one leader and one data hash within 5000 ms (median 311 ms, slowest 574 ms). 8 kept the original's leader. All copies were started in 5668 ms.
- Identical start: 27 members of the original and every copy hash their data at revision 1002: agree = true.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 3839856 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 0.6 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | crash | 4 | 201 | 0 | 72 | yes | false |
| 10 | crash | 4 | 243 | 0 | 77 | yes | false |
| 11 | hibernate | 4 | 231 | 1 | 78 | yes | true |
| 12 | none | 0 | 350 | 0 | 104 | yes | false |
| 13 | blackout | 4 | 119 | 0 | 79 | yes | false |
| 14 | none | 0 | 298 | 0 | 58 | yes | false |
| 15 | pause | 4 | 225 | 2 | 75 | yes | true |
| 16 | pause | 0 | 0 | 0 | 0 | - | false |
- Fork or boot: reaching the state of the cut took 8.3 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 1.4 s by starting a copy (median, until it settled): 6 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
