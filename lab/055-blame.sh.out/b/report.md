# Scry run 2026-12-23T06:11:11Z

- Cut: traffic between machines was held for 2178 ms; the machines were paused for 1722 ms; the points were ready 1692 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | pause | 4 | 186 | 0 | 66 | yes | false |
| 2 | pause | 4 | 178 | 0 | 68 | yes | false |
| 3 | pause | 4 | 249 | 2 | 101 | yes | true |
| 4 | pause | 4 | 196 | 17 | 75 | yes | true |
| 5 | pause | 4 | 231 | 0 | 87 | yes | false |
| 6 | pause | 4 | 218 | 0 | 93 | yes | false |
| 7 | pause | 4 | 218 | 0 | 82 | yes | false |
| 8 | pause | 4 | 251 | 1 | 85 | yes | true |


## Which fault broke copy 3

The leader at the cut, which copies keep, was n1.

    0 of 4 broken (0 to 49%)  no fault
    2 of 4 broken (15 to 85%)  all its faults: pause n3 at 10.0s for 8.0s, pause n1 at 28.0s for 8.0s, pause n3 at 46.1s for 8.0s, pause n3 at 64.1s for 8.0s
    1 of 4 broken (5 to 70%)  pause n3 at 10.0s for 8.0s, pause n1 at 28.0s for 8.0s
    0 of 4 broken (0 to 49%)  pause n3 at 10.0s for 8.0s
    2 of 4 broken (15 to 85%)  pause n1 at 28.0s for 8.0s

Guilty: pause n1 at 28.0s for 8.0s (64 copies run to find it).

On the other members:

    0 of 4 broken (0 to 49%)  pause n2 at 28.0s for 8.0s
    2 of 4 broken (15 to 85%)  pause n3 at 28.0s for 8.0s

Moved earlier and later:

    1 of 4 broken (5 to 70%)  pause n1 at 24.0s for 8.0s
    0 of 4 broken (0 to 49%)  pause n1 at 26.0s for 8.0s
    0 of 4 broken (0 to 49%)  pause n1 at 27.0s for 8.0s
    4 of 4 broken (51 to 100%)  pause n1 at 28.0s for 8.0s
    1 of 4 broken (5 to 70%)  pause n1 at 29.0s for 8.0s
    4 of 4 broken (51 to 100%)  pause n1 at 30.0s for 8.0s
    1 of 4 broken (5 to 70%)  pause n1 at 32.0s for 8.0s

It broke when it started between 24.0 s and 32.0 s.

Shorter:

    2 of 4 broken (15 to 85%)  pause n1 at 28.0s for 4.0s
    0 of 4 broken (0 to 49%)  pause n1 at 28.0s for 2.0s
    0 of 4 broken (0 to 49%)  pause n1 at 28.0s for 1.0s


Cleanup: every machine, point, disk and network this run made is removed
