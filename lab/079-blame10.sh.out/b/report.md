# Scry run 2026-12-24T14:33:14Z

- Cut: traffic between machines was held for 632 ms; the machines were paused for 0 ms; the points were ready 1388 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | pause | 4 | 188 | 0 | 71 | yes | false |
| 2 | pause | 4 | 191 | 1 | 72 | yes | true |
| 3 | pause | 6 | 44 | 0 | 44 | yes | false |
| 4 | pause | 0 | 0 | 0 | 0 | - | false |
| 5 | pause | 4 | 264 | 2 | 76 | yes | true |
| 6 | pause | 4 | 236 | 1 | 71 | yes | true |
| 7 | pause | 4 | 158 | 0 | 62 | yes | false |
| 8 | pause | 4 | 211 | 0 | 74 | yes | false |


## Which fault broke copy 2

The leader at the cut, which copies keep, was n3.

A set of faults counts as breaking it only when it breaks clearly more copies than no fault does (one-sided Fisher test against the no-fault copies, p < 0.1).

    5 of 20 broken (11 to 47%)  no fault
    5 of 10 broken (24 to 76%)  all its faults: pause n2 at 10.0s for 8.0s, pause n2 at 28.0s for 8.0s, pause n2 at 46.1s for 8.0s, pause n3 at 64.1s for 8.0s

No set of its faults breaks it clearly more often than no fault (30 copies run).


Cleanup: every machine, point, disk and network this run made is removed
