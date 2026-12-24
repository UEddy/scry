# Scry run 2026-12-24T14:46:51Z

- Cut: traffic between machines was held for 704 ms; the machines were paused for 0 ms; the points were ready 1751 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | pause | 4 | 241 | 0 | 77 | yes | false |
| 2 | pause | 4 | 254 | 3 | 76 | yes | true |
| 3 | pause | 4 | 237 | 0 | 63 | yes | false |
| 4 | pause | 4 | 188 | 0 | 65 | yes | false |
| 5 | pause | 4 | 245 | 1 | 79 | yes | true |
| 6 | pause | 4 | 223 | 0 | 88 | yes | false |
| 7 | pause | 4 | 232 | 0 | 74 | yes | false |
| 8 | pause | 4 | 219 | 1 | 66 | yes | true |


## Which fault broke copy 2

The leader at the cut, which copies keep, was n1.

A set of faults counts as breaking it only when it breaks clearly more copies than no fault does (one-sided Fisher test against the no-fault copies, p < 0.1).

    0 of 20 broken (0 to 16%)  no fault
    8 of 10 broken (49 to 94%)  all its faults: pause n2 at 10.0s for 8.0s, pause n2 at 28.0s for 8.0s, pause n2 at 46.1s for 8.0s, pause n3 at 64.2s for 8.0s
    2 of 10 broken (6 to 51%)  pause n2 at 10.0s for 8.0s, pause n2 at 28.0s for 8.0s
    4 of 10 broken (17 to 69%)  pause n2 at 46.1s for 8.0s, pause n3 at 64.2s for 8.0s
    2 of 10 broken (6 to 51%)  pause n2 at 46.1s for 8.0s
    0 of 10 broken (0 to 28%)  pause n3 at 64.2s for 8.0s

Guilty: pause n2 at 46.1s for 8.0s, pause n3 at 64.2s for 8.0s (70 copies run to find it).


Cleanup: every machine, point, disk and network this run made is removed
