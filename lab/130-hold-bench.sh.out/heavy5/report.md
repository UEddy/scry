# Scry run 2026-12-30T12:16:16Z

- Cut: traffic between machines was held for 969 ms; the machines were paused for 0 ms; the points were ready 3144 ms after the first pause.
- Settle: 8 of 8 copies had one leader and one data hash within 5000 ms (median 2242 ms, slowest 3875 ms). 4 kept the original's leader. All copies were started in 19139 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1646; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (184 connections, 12793656 bytes compared; 720 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.1 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 311 | 0 | 29920 | yes | false |
- Connections through the fork: of 184 connections between machines open at the cut (over every copy), 120 carried on unbroken and 64 ended; 64 were opened anew. 180 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 11.2 s by booting a cluster (8.6 s) and writing 0 MiB into it, 9.0 s by starting a copy (median): 1.2 times faster.
- Fork or boot, until every member's data is checked equal: 11.2 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 10.1 s by starting a copy (median): 1.1 times faster.


Cleanup: every machine, point, disk and network this run made is removed
