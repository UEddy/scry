# Scry run 2026-12-24T14:23:01Z

- Cut: traffic between machines was held for 564 ms; the machines were paused for 0 ms; the points were ready 1878 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | pause | 5 | 120 | 1 | 73 | yes | true |
| 2 | pause | 5 | 137 | 0 | 62 | yes | false |
| 3 | pause | 4 | 223 | 1 | 76 | yes | true |
| 4 | pause | 4 | 0 | 0 | 0 | - | false |
| 5 | pause | 6 | 203 | 1 | 50 | yes | true |
| 6 | pause | 4 | 237 | 0 | 74 | yes | false |
| 7 | pause | 4 | 255 | 1 | 76 | yes | true |
| 8 | pause | 4 | 202 | 1 | 63 | yes | true |


## Which fault broke copy 1

The leader at the cut, which copies keep, was n1.

    1 of 10 broken (2 to 40%)  no fault

Guilty: no fault (10 copies run to find it).


Cleanup: every machine, point, disk and network this run made is removed
