# Scry run 2026-12-23T01:18:25Z

- Cut: traffic between machines was held for 2168 ms; the machines were paused for 1708 ms; the points were ready 1677 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | crash | 4 | 239 | 0 | 66 | yes | false |
| 2 | pause | 4 | 240 | 3 | 81 | yes | true |
| 3 | none | 0 | 349 | 0 | 97 | yes | false |
| 4 | hibernate | 4 | 173 | 1 | 72 | yes | true |


## Which fault broke copy 2

The leader at the cut, which copies keep, was n3.

    0 of 4 broken (0 to 49%)  no fault
    1 of 4 broken (5 to 70%)  all its faults: pause n2 at 10.0s for 8.0s, pause n1 at 28.1s for 8.0s, pause n1 at 46.2s for 8.0s, pause n3 at 64.2s for 8.0s
    3 of 4 broken (30 to 95%)  pause n2 at 10.0s for 8.0s, pause n1 at 28.1s for 8.0s
    2 of 4 broken (15 to 85%)  pause n2 at 10.0s for 8.0s

Guilty: pause n2 at 10.0s for 8.0s (60 copies run to find it).

On the other members:

    1 of 4 broken (5 to 70%)  pause n1 at 10.0s for 8.0s
    2 of 4 broken (15 to 85%)  pause n3 at 10.0s for 8.0s

Moved earlier and later:

    4 of 4 broken (51 to 100%)  pause n2 at 10.0s for 8.0s
    2 of 4 broken (15 to 85%)  pause n2 at 11.0s for 8.0s
    0 of 4 broken (0 to 49%)  pause n2 at 12.0s for 8.0s
    1 of 4 broken (5 to 70%)  pause n2 at 14.0s for 8.0s
    2 of 4 broken (15 to 85%)  pause n2 at 6.0s for 8.0s
    2 of 4 broken (15 to 85%)  pause n2 at 8.0s for 8.0s
    1 of 4 broken (5 to 70%)  pause n2 at 9.0s for 8.0s

It broke when it started between 6.0 s and 14.0 s.

Shorter:

    2 of 4 broken (15 to 85%)  pause n2 at 10.0s for 4.0s
    0 of 4 broken (0 to 49%)  pause n2 at 10.0s for 2.0s
    0 of 4 broken (0 to 49%)  pause n2 at 10.0s for 1.0s


Cleanup: every machine, point, disk and network this run made is removed
