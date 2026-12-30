# Scry run 2026-12-30T12:59:33Z

- Cut: traffic between machines was held for 860 ms; the machines were paused for 0 ms; the points were ready 2983 ms after the first pause.
- Settle: 6 of 8 copies had one leader and one data hash within 5000 ms (median 1910 ms, slowest 18732 ms). 5 kept the original's leader. All copies were started in 30531 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1050; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 4453320 bytes compared; 0 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.2 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 362 | 0 | 3718 | yes | false |
- Connections through the fork: of 184 connections between machines open at the cut (over every copy), 161 carried on unbroken and 23 ended; 19 were opened anew. 168 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 12.2 s by booting a cluster (9.6 s) and writing 0 MiB into it, 4.6 s by starting a copy (median): 2.6 times faster.
- Fork or boot, until every member's data is checked equal: 12.2 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 6.7 s by starting a copy (median): 1.8 times faster.


Cleanup: every machine, point, disk and network this run made is removed
