# Scry run 2026-12-30T13:13:52Z

- Cut: traffic between machines was held for 1159 ms; the machines were paused for 0 ms; the points were ready 2931 ms after the first pause.
- Settle: 6 of 8 copies had one leader and one data hash within 5000 ms (median 1865 ms, slowest 9203 ms). 6 kept the original's leader. All copies were started in 22865 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1050; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (192 connections, 5421776 bytes compared; 744 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.1 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 364 | 0 | 3691 | yes | false |
- Connections through the fork: of 192 connections between machines open at the cut (over every copy), 160 carried on unbroken and 32 ended; 22 were opened anew. 168 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 9.8 s by booting a cluster (6.8 s) and writing 0 MiB into it, 4.9 s by starting a copy (median): 2.0 times faster.
- Fork or boot, until every member's data is checked equal: 9.8 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 5.8 s by starting a copy (median): 1.7 times faster.


Cleanup: every machine, point, disk and network this run made is removed
