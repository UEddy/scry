# Scry run 2026-12-30T09:21:49Z

- Cut: traffic between machines was held for 579 ms; the machines were paused for 0 ms; the points were ready 2128 ms after the first pause.
- Settle: 5 of 8 copies had one leader and one data hash within 5000 ms (median 859 ms, slowest 10463 ms). 5 kept the original's leader. All copies were started in 34997 ms.
- Identical start: 20 members of the original and every copy hashed their data at revision 1050; 0 with another hash, 2 with no answer.
- Cut check: in 7 of 7 copies, no machine's point had received a byte that the other end's point had not sent (161 connections, 4692422 bytes compared; 910 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 7.0 GiB; the host's available memory fell by 1.1 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | pause | 4 | 214 | 0 | 2998 | yes | false |
| 10 | pause | 4 | 242 | 1 | 2765 | yes | true |
| 11 | pause | 4 | 234 | 2 | 2411 | yes | true |
| 12 | pause | 4 | 230 | 0 | 2775 | yes | false |
- Connections through the fork: of 138 connections between machines open at the cut (over every copy), 131 carried on unbroken and 7 ended; 5 were opened anew. 0 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.3 s by booting a cluster (6.6 s) and writing 0 MiB into it, 2.6 s by starting a copy (median): 3.5 times faster.
- Fork or boot, until every member's data is checked equal: 9.3 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 4.1 s by starting a copy (median): 2.3 times faster.


Cleanup: every machine, point, disk and network this run made is removed
