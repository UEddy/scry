# Scry run 2026-12-24T15:53:45Z

- Cut: traffic between machines was held for 646 ms; the machines were paused for 0 ms; the points were ready 2849 ms after the first pause.

| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |
|---|---|---|---|---|---|---|---|
| 1 | shrink+slow | 8 | 5539 | 0 | 5221 | yes | false |
| 2 | isolate+slow | 8 | 2065 | 0 | 1892 | yes | false |
| 3 | none | 0 | 7318 | 0 | 6397 | yes | false |
| 4 | deafen+slow | 8 | 2102 | 0 | 1850 | yes | false |
| 5 | hibernate+deafen | 8 | 2303 | 0 | 1991 | yes | false |
| 6 | pause+deafen | 8 | 1801 | 0 | 1753 | yes | false |
| 7 | kill+deafen | 8 | 2592 | 0 | 2658 | timeout | false |
| 8 | crash+isolate | 8 | 2591 | 0 | 2359 | yes | false |
| 9 | diskfull+deafen | 2 | 2201 | 0 | 1868 | yes | false |
| 10 | hibernate+kill | 8 | 2054 | 0 | 2014 | timeout | false |
| 11 | pause+slow | 8 | 2454 | 0 | 2177 | yes | false |
| 12 | clock+deafen | 8 | 4842 | 0 | 4992 | yes | false |


Cleanup: every machine, point, disk and network this run made is removed
