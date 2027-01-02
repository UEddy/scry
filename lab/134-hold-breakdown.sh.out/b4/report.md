# Scry run 2027-01-02T07:59:50Z

- Cut: traffic between machines was held for 1090 ms; the machines were paused for 0 ms; the points were ready 3532 ms after the first pause.
- Settle: 4 of 8 copies had one leader and one data hash within 5000 ms (median 9417 ms, slowest 15114 ms). 4 kept the original's leader. All copies were started in 28354 ms.
- Identical start: 27 members of the original and every copy hashed their data at revision 1607; 0 with another hash, 0 with no answer.
- Cut check: in 8 of 8 copies, no machine's point had received a byte that the other end's point had not sent (176 connections, 13356248 bytes compared; 1232 bytes were in flight and are lost at the cut).
- Memory: the copies' machines were given 8.0 GiB; the host's available memory fell by 1.3 GiB while they ran.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 9 | none | 0 | 310 | 0 | 29828 | yes | false |
- Connections through the fork: of 176 connections between machines open at the cut (over every copy), 142 carried on unbroken and 34 ended; 35 were opened anew. 81 bytes that were in flight at the cut were sent again, so none was lost.
- Fork or boot, until the cluster serves at the cut's state: 10.2 s by booting a cluster (7.1 s) and writing 0 MiB into it, 6.4 s by starting a copy (median): 1.6 times faster.
- Fork or boot, until every member's data is checked equal: 10.2 s by booting and filling a cluster (0.0 s of it writing 0 MiB), 16.1 s by starting a copy (median): 0.6 times faster.


Cleanup: every machine, point, disk and network this run made is removed
