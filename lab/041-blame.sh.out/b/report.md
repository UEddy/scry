# Scry run 2026-12-22T23:43:35Z

- Cut: traffic between machines was held for 2082 ms; the machines were paused for 1670 ms; the points were ready 1637 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | none | 0 | 279 | 0 | 104 | yes | false |
| 2 | crash | 4 | 174 | 2 | 75 | yes | true |
| 3 | kill | 4 | 143 | 0 | 70 | yes | false |
| 4 | isolate | 4 | 104 | 1 | 66 | yes | true |
| 5 | pause | 4 | 195 | 3 | 79 | yes | true |
| 6 | slow | 4 | 203 | 1 | 94 | yes | true |
| 7 | hibernate | 4 | 185 | 1 | 65 | yes | true |
| 8 | deafen | 4 | 219 | 18 | 88 | yes | true |

- Replay of copy 2 (crash, seed 8): failed again in 2 of 2 runs (copies [9 10]).
- Replay of copy 4 (isolate, seed 4): failed again in 1 of 2 runs (copies [11 12]).
- Replay of copy 5 (pause, seed 3): failed again in 2 of 2 runs (copies [13 14]).
- Replay of copy 6 (slow, seed 6): failed again in 2 of 2 runs (copies [15 16]).
- Replay of copy 7 (hibernate, seed 7): failed again in 2 of 2 runs (copies [17 18]).
- Replay of copy 8 (deafen, seed 5): failed again in 2 of 2 runs (copies [19 20]).

## Which fault broke copy 2

    0 of 2 broken (0 to 66%)  no fault
    2 of 2 broken (34 to 100%)  all its faults: crash n2 at 10.0s for 8.0s, crash n1 at 31.0s for 8.0s, crash n3 at 51.8s for 8.0s, crash n2 at 72.2s for 8.0s
    0 of 2 broken (0 to 66%)  crash n2 at 10.0s for 8.0s, crash n1 at 31.0s for 8.0s
    0 of 2 broken (0 to 66%)  crash n3 at 51.8s for 8.0s, crash n2 at 72.2s for 8.0s
    0 of 2 broken (0 to 66%)  crash n2 at 10.0s for 8.0s
    1 of 2 broken (9 to 91%)  crash n1 at 31.0s for 8.0s

Guilty: crash n1 at 31.0s for 8.0s (38 copies run to find it).

Moved earlier and later:

    1 of 2 broken (9 to 91%)  crash n1 at 25.0s for 8.0s
    0 of 2 broken (0 to 66%)  crash n1 at 27.0s for 8.0s
    1 of 2 broken (9 to 91%)  crash n1 at 29.0s for 8.0s
    0 of 2 broken (0 to 66%)  crash n1 at 30.0s for 8.0s
    1 of 2 broken (9 to 91%)  crash n1 at 30.5s for 8.0s
    2 of 2 broken (34 to 100%)  crash n1 at 31.0s for 8.0s
    0 of 2 broken (0 to 66%)  crash n1 at 31.5s for 8.0s
    0 of 2 broken (0 to 66%)  crash n1 at 32.0s for 8.0s
    1 of 2 broken (9 to 91%)  crash n1 at 33.0s for 8.0s
    0 of 2 broken (0 to 66%)  crash n1 at 35.0s for 8.0s
    0 of 2 broken (0 to 66%)  crash n1 at 37.0s for 8.0s

It broke when it started between 25.0 s and 33.0 s.

Shorter:

    0 of 2 broken (0 to 66%)  crash n1 at 31.0s for 4.0s
    1 of 2 broken (9 to 91%)  crash n1 at 31.0s for 2.0s
    1 of 2 broken (9 to 91%)  crash n1 at 31.0s for 1.0s


Cleanup: every machine, point, disk and network this run made is removed
