# Scry run 2026-12-24T15:59:37Z

- Cut: traffic between machines was held for 847 ms; the machines were paused for 0 ms; the points were ready 2891 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | isolate+slow | 8 | 2032 | 0 | 2150 | yes | false |
| 2 | deafen | 4 | 2391 | 0 | 2714 | yes | false |
| 3 | isolate | 4 | 3937 | 0 | 4365 | yes | false |
| 4 | pause | 4 | 5143 | 0 | 6109 | yes | false |
| 5 | none | 0 | 5390 | 0 | 5796 | yes | false |
| 6 | deafen+slow | 8 | 1991 | 0 | 2137 | yes | false |
| 7 | none | 0 | 5527 | 0 | 5914 | yes | false |
| 8 | deafen | 4 | 3911 | 0 | 4247 | yes | false |
| 9 | isolate | 4 | 3118 | 0 | 3395 | yes | false |
| 10 | pause | 4 | 3311 | 0 | 3930 | yes | false |
| 11 | deafen+slow | 8 | 1799 | 0 | 1931 | yes | false |
| 12 | isolate+slow | 8 | 2795 | 0 | 3020 | yes | false |


Cleanup: every machine, point, disk and network this run made is removed
