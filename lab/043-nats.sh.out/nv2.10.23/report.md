# Scry run 2026-12-23T00:25:01Z

- Cut: traffic between machines was held for 1945 ms; the machines were paused for 1578 ms; the points were ready 1527 ms after the first pause.
- Settle: 4 of 4 copies had one leader and one data hash within 5000 ms (median 1137 ms, slowest 1141 ms). 0 kept the original's leader. All copies were started in 4520 ms.
- Cut check: in 4 of 4 copies, no machine's point had received a byte that the other end's point had not sent (56 connections, 343652 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 4.0 GiB; the host's available memory fell by 0.3 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 5 | crash | 2 | 5969 | 32 | 0 | - | true |
| 6 | none | 0 | 9558 | 31 | 0 | - | true |
| 7 | kill | 3 | 13710 | 48 | 0 | - | true |
| 8 | crash | 2 | 7397 | 38 | 0 | - | true |
| 9 | kill | 3 | 11050 | 36 | 0 | - | true |
| 10 | none | 0 | 18208 | 52 | 0 | - | true |
| 11 | crash | 3 | 10839 | 40 | 0 | - | true |
| 12 | crash | 3 | 9464 | 32 | 0 | - | true |
- Fork or boot: reaching the state of the cut took 4.1 s by booting and filling a cluster (0.0 s of it writing 0 MiB), and 4.4 s by starting a copy (median, until it settled): 1 times faster per try.


Cleanup: every machine, point, disk and network this run made is removed
