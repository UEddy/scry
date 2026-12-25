# Scry run 2026-12-25T09:28:05Z

- Cut: traffic between machines was held for 451 ms; the machines were paused for 0 ms; the points were ready 2307 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | pause | 4 | 232 | 3 | 76 | yes | true |
| 2 | pause | 4 | 249 | 0 | 78 | yes | false |
| 3 | pause | 4 | 253 | 2 | 78 | yes | true |
| 4 | pause | 4 | 220 | 0 | 65 | yes | false |
| 5 | pause | 4 | 258 | 2 | 92 | yes | true |
| 6 | pause | 4 | 245 | 4 | 71 | yes | true |
| 7 | pause | 4 | 270 | 1 | 75 | yes | true |
| 8 | pause | 4 | 223 | 1 | 72 | yes | true |


## Which fault broke copy 1

The leader at the cut, which copies keep, was n3.

A set of faults counts as breaking it only when it breaks clearly more copies than no fault does (one-sided Fisher test against the no-fault copies, p < 0.1).

    2 of 20 broken (3 to 30%)  no fault
    6 of 10 broken (31 to 83%)  all its faults: pause n1 at 10.0s for 8.0s, pause n3 at 28.1s for 8.0s, pause n3 at 46.1s for 8.0s, pause n2 at 64.1s for 8.0s
    5 of 10 broken (24 to 76%)  pause n1 at 10.0s for 8.0s, pause n3 at 28.1s for 8.0s
    4 of 10 broken (17 to 69%)  pause n1 at 10.0s for 8.0s

Guilty: pause n1 at 10.0s for 8.0s (160 copies run to find it).

Which messages it takes: the guilty faults again, 10 copies a try, each time with what one machine sends to one other held back from 1.0 s before the fault to 1.0 s after it starts, then let go:

    ########............ 4 of 10 broken (17 to 69%)  nothing held back: pause n1 at 10.0s for 8.0s
    ##.................. 1 of 10 broken (2 to 40%)  held back: c to n1
    .................... 0 of 10 broken (0 to 28%)  held back: c to n2   <- without it, less often
    ####................ 2 of 10 broken (6 to 51%)  held back: c to n3
    ##.................. 1 of 10 broken (2 to 40%)  held back: n1 to c
    ########............ 4 of 10 broken (17 to 69%)  held back: n1 to n2
    ##.................. 1 of 10 broken (2 to 40%)  held back: n1 to n2 (their own traffic)
    ######.............. 3 of 10 broken (11 to 60%)  held back: n1 to n2 (client traffic)
    ##.................. 1 of 10 broken (2 to 40%)  held back: n1 to n3
    ##.................. 1 of 10 broken (2 to 40%)  held back: n1 to n3 (their own traffic)
    ########............ 4 of 10 broken (17 to 69%)  held back: n1 to n3 (client traffic)
    ##.................. 1 of 10 broken (2 to 40%)  held back: n2 to c
    ######.............. 3 of 10 broken (11 to 60%)  held back: n2 to n1
    ####................ 2 of 10 broken (6 to 51%)  held back: n2 to n1 (their own traffic)
    ######.............. 3 of 10 broken (11 to 60%)  held back: n2 to n1 (client traffic)
    .................... 0 of 10 broken (0 to 28%)  held back: n2 to n3   <- without it, less often
    ##.................. 1 of 10 broken (2 to 40%)  held back: n2 to n3 (their own traffic)
    ######.............. 3 of 10 broken (11 to 60%)  held back: n2 to n3 (client traffic)
    .................... 0 of 10 broken (0 to 28%)  held back: n3 to c   <- without it, less often
    .................... 0 of 10 broken (0 to 28%)  held back: n3 to n1   <- without it, less often
    ######.............. 3 of 10 broken (11 to 60%)  held back: n3 to n1 (their own traffic)
    ##.................. 1 of 10 broken (2 to 40%)  held back: n3 to n1 (client traffic)
    ####................ 2 of 10 broken (6 to 51%)  held back: n3 to n2
    ########............ 4 of 10 broken (17 to 69%)  held back: n3 to n2 (their own traffic)
    ####................ 2 of 10 broken (6 to 51%)  held back: n3 to n2 (client traffic)

It takes what went from c to n2; n2 to n3; n3 to c; n3 to n1 (250 copies run).

On the other members:

    2 of 10 broken (6 to 51%)  pause n2 at 10.0s for 8.0s
    1 of 10 broken (2 to 40%)  pause n3 at 10.0s for 8.0s

Moved earlier and later:

    10 of 10 broken (72 to 100%)  pause n1 at 10.0s for 8.0s
    2 of 10 broken (6 to 51%)  pause n1 at 11.0s for 8.0s
    4 of 10 broken (17 to 69%)  pause n1 at 12.0s for 8.0s
    3 of 10 broken (11 to 60%)  pause n1 at 14.0s for 8.0s
    3 of 10 broken (11 to 60%)  pause n1 at 6.0s for 8.0s
    4 of 10 broken (17 to 69%)  pause n1 at 8.0s for 8.0s
    0 of 10 broken (0 to 28%)  pause n1 at 9.0s for 8.0s

It broke when it started between 8.0 s and 12.0 s.

Shorter:

    4 of 10 broken (17 to 69%)  pause n1 at 10.0s for 4.0s
    1 of 10 broken (2 to 40%)  pause n1 at 10.0s for 2.0s
    0 of 10 broken (0 to 28%)  pause n1 at 10.0s for 1.0s


Cleanup: every machine, point, disk and network this run made is removed
