# Scry run 2026-12-22T23:32:05Z

- Cut: traffic between machines was held for 1907 ms; the machines were paused for 1552 ms; the points were ready 1521 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | none | 0 | 69 | 2 | 76 | yes | true |
| 2 | diskfull | 1 | 71 | 5 | 99 | yes | true |
| 3 | shrink | 3 | 71 | 1 | 76 | yes | true |
| 4 | crash | 3 | 53 | 0 | 72 | yes | false |
| 5 | pause | 3 | 49 | 0 | 63 | yes | false |
| 6 | hibernate | 3 | 44 | 2 | 55 | yes | true |
| 7 | isolate | 3 | 39 | 1 | 61 | yes | true |
| 8 | clock | 3 | 68 | 1 | 81 | yes | true |
| 9 | slow | 3 | 53 | 3 | 76 | yes | true |
| 10 | deafen | 3 | 51 | 3 | 70 | yes | true |


Cleanup: every machine, point, disk and network this run made is removed
