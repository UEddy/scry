# Scry run 2026-12-24T06:11:53Z

- Cut: traffic between machines was held for 3308 ms; the machines were paused for 2955 ms; the points were ready 2924 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | slow | 4 | 249 | 3 | 97 | yes | true |
| 2 | crash | 4 | 237 | 1 | 77 | yes | true |
| 3 | hibernate | 4 | 227 | 1 | 66 | yes | true |
| 4 | none | 0 | 342 | 0 | 104 | yes | false |
| 5 | pause | 4 | 199 | 0 | 70 | yes | false |
| 6 | isolate | 4 | 149 | 16 | 70 | yes | true |
| 7 | deafen | 4 | 262 | 0 | 92 | yes | false |
| 8 | shrink | 4 | 343 | 0 | 104 | yes | false |


Cleanup: every machine, point, disk and network this run made is removed
