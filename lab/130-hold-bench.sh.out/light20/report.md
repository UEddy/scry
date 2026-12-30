# Scry run 2026-12-30T13:42:30Z

- Cut: traffic between machines was held for 1350 ms; the machines were paused for 0 ms; the points were ready 3121 ms after the first pause.
- Settle: 3 of 8 copies had one leader and one data hash within 5000 ms (median 6185 ms, slowest 18553 ms). 3 kept the original's leader. All copies were started in 28798 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1050; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (176 connections, 5410304 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.2 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 363 | 0 | 3710 | yes | false |
- Connections through the fork: of 176 connections between machines open at the cut (over every copy), 132 carried on unbroken and 44 ended; 46 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 13.8 s by booting a cluster (10.8 s) and writing 0 MiB into it, 7.2 s by starting a copy (median): 1.9 times faster.
- Fork or boot, until every member's data is checked equal: 13.8 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 10.1 s by starting a copy (median): 1.4 times faster.


Cleanup: every machine, point, disk and network this run made is removed
