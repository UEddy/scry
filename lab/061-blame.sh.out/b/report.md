# Scry run 2026-12-24T06:14:01Z

- Cut: traffic between machines was held for 3290 ms; the machines were paused for 2947 ms; the points were ready 2908 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | pause | 4 | 203 | 1 | 76 | yes | true |
| 2 | pause | 4 | 246 | 3 | 93 | yes | true |
| 3 | pause | 4 | 215 | 3 | 75 | yes | true |
| 4 | pause | 4 | 278 | 3 | 96 | yes | true |
| 5 | pause | 4 | 275 | 1 | 88 | yes | true |
| 6 | pause | 4 | 251 | 0 | 87 | yes | false |
| 7 | pause | 4 | 222 | 19 | 75 | yes | true |
| 8 | pause | 4 | 221 | 3 | 75 | yes | true |


## Which fault broke copy 1

The leader at the cut, which copies keep, was n3.

    0 of 4 broken (0 to 49%)  no fault
    2 of 4 broken (15 to 85%)  all its faults: pause n2 at 10.0s for 8.0s, pause n1 at 28.1s for 8.0s, pause n3 at 46.1s for 8.0s, pause n2 at 64.3s for 8.0s
    2 of 4 broken (15 to 85%)  pause n2 at 10.0s for 8.0s, pause n1 at 28.1s for 8.0s
    0 of 4 broken (0 to 49%)  pause n2 at 10.0s for 8.0s
    1 of 4 broken (5 to 70%)  pause n1 at 28.1s for 8.0s

Guilty: pause n1 at 28.1s for 8.0s (64 copies run to find it).

On the other members:

    0 of 4 broken (0 to 49%)  pause n2 at 28.1s for 8.0s
    0 of 4 broken (0 to 49%)  pause n3 at 28.1s for 8.0s

Moved earlier and later:

    2 of 4 broken (15 to 85%)  pause n1 at 24.1s for 8.0s
    3 of 4 broken (30 to 95%)  pause n1 at 26.1s for 8.0s
    3 of 4 broken (30 to 95%)  pause n1 at 27.1s for 8.0s
    4 of 4 broken (51 to 100%)  pause n1 at 28.1s for 8.0s
    1 of 4 broken (5 to 70%)  pause n1 at 29.1s for 8.0s
    3 of 4 broken (30 to 95%)  pause n1 at 30.1s for 8.0s
    3 of 4 broken (30 to 95%)  pause n1 at 32.1s for 8.0s

It broke when it started between 24.1 s and 32.1 s.

Shorter:

    2 of 4 broken (15 to 85%)  pause n1 at 28.1s for 4.0s
    0 of 4 broken (0 to 49%)  pause n1 at 28.1s for 2.0s
    0 of 4 broken (0 to 49%)  pause n1 at 28.1s for 1.0s


Cleanup: every machine, point, disk and network this run made is removed
