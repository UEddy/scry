# Scry run 2026-12-24T13:48:50Z

- Cut: traffic between machines was held for 636 ms; the machines were paused for 0 ms; the points were ready 2793 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | isolate | 4 | 216 | 0 | 84 | yes | false |
| 2 | pause | 4 | 247 | 1 | 82 | yes | true |
| 3 | hibernate | 4 | 261 | 1 | 77 | yes | true |
| 4 | crash | 4 | 235 | 1 | 78 | yes | true |
| 5 | none | 0 | 340 | 0 | 104 | yes | false |
| 6 | shrink | 4 | 344 | 0 | 104 | yes | false |
| 7 | deafen | 4 | 234 | 1 | 92 | yes | true |
| 8 | slow | 4 | 222 | 1 | 87 | yes | true |
| 9 | clock | 4 | 297 | 0 | 102 | yes | false |
| 10 | diskfull | 1 | 148 | 1 | 116 | yes | true |
| 11 | kill | 4 | 210 | 0 | 83 | yes | false |
| 12 | blackout | 4 | 104 | 0 | 55 | yes | false |


Cleanup: every machine, point, disk and network this run made is removed
