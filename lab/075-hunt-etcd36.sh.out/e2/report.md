# Scry run 2026-12-24T13:53:00Z

- Cut: traffic between machines was held for 610 ms; the machines were paused for 0 ms; the points were ready 2863 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | isolate | 4 | 266 | 0 | 92 | yes | false |
| 2 | hibernate | 4 | 236 | 12 | 70 | yes | true |
| 3 | none | 0 | 343 | 0 | 102 | yes | false |
| 4 | crash | 4 | 207 | 1 | 73 | yes | true |
| 5 | pause | 4 | 250 | 0 | 87 | yes | false |
| 6 | shrink | 4 | 341 | 0 | 104 | yes | false |
| 7 | deafen | 4 | 220 | 1 | 92 | yes | true |
| 8 | slow | 4 | 210 | 1 | 91 | yes | true |
| 9 | clock | 4 | 302 | 0 | 103 | yes | false |
| 10 | diskfull | 1 | 176 | 1 | 120 | yes | true |
| 11 | kill | 4 | 177 | 1 | 80 | yes | true |
| 12 | blackout | 4 | 105 | 0 | 54 | yes | false |


Cleanup: every machine, point, disk and network this run made is removed
