// Written by docs/build.py from Scry's report.json files.
const RUNS = [
 {
  "name": "116-etcd-3.4.3",
  "started": "2026-12-31T22:44:33Z",
  "store": "etcd-v3.4.3",
  "duration": 80000,
  "cut": {
   "capture": 7,
   "held": 91,
   "connections": 23,
   "bytes": 482780,
   "ok": true
  },
  "settle": {
   "copies": 16,
   "within": 14,
   "within_ms": 5000,
   "p50": 2261,
   "kept_leader": 10
  },
  "boot_ms": 9603,
  "copies": [
   {
    "copy": 17,
    "kind": "isolate",
    "broken": true,
    "events": [
     {
      "member": "n1",
      "at": 10000,
      "for": 8132
     },
     {
      "member": "n3",
      "at": 28132,
      "for": 8111
     },
     {
      "member": "n3",
      "at": 46244,
      "for": 8123
     },
     {
      "member": "n2",
      "at": 64367,
      "for": 8116
     }
    ],
    "lock": {
     "confirmed": 127,
     "lost": 1,
     "overlaps": 22
    },
    "register": {
     "ops": 57,
     "ordered": true
    }
   },
   {
    "copy": 18,
    "kind": "pause",
    "broken": true,
    "events": [
     {
      "member": "n2",
      "at": 10002,
      "for": 8035
     },
     {
      "member": "n1",
      "at": 28038,
      "for": 8038
     },
     {
      "member": "n1",
      "at": 46080,
      "for": 8033
     },
     {
      "member": "n3",
      "at": 64115,
      "for": 8037
     }
    ],
    "lock": {
     "confirmed": 245,
     "lost": 2,
     "overlaps": 72
    },
    "register": {
     "ops": 73,
     "ordered": true
    }
   },
   {
    "copy": 19,
    "kind": "none",
    "broken": false,
    "events": [],
    "lock": {
     "confirmed": 360,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 102,
     "ordered": true
    }
   },
   {
    "copy": 20,
    "kind": "hibernate",
    "broken": true,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 8393
     },
     {
      "member": "n2",
      "at": 28394,
      "for": 8424
     },
     {
      "member": "n2",
      "at": 46819,
      "for": 8485
     },
     {
      "member": "n3",
      "at": 65305,
      "for": 8393
     }
    ],
    "lock": {
     "confirmed": 165,
     "lost": 1,
     "overlaps": 63
    },
    "register": {
     "ops": 63,
     "ordered": true
    }
   },
   {
    "copy": 21,
    "kind": "crash",
    "broken": false,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 10715
     },
     {
      "member": "n3",
      "at": 30716,
      "for": 10543
     },
     {
      "member": "n1",
      "at": 51259,
      "for": 10445
     },
     {
      "member": "n1",
      "at": 71704,
      "for": 10558
     }
    ],
    "lock": {
     "confirmed": 247,
     "lost": 0,
     "overlaps": 57
    },
    "register": {
     "ops": 81,
     "ordered": true
    }
   },
   {
    "copy": 22,
    "kind": "shrink",
    "broken": false,
    "events": [
     {
      "member": "n1",
      "at": 10002,
      "for": 8023
     },
     {
      "member": "n2",
      "at": 28028,
      "for": 8021
     },
     {
      "member": "n2",
      "at": 46050,
      "for": 8020
     },
     {
      "member": "n2",
      "at": 64071,
      "for": 8021
     }
    ],
    "lock": {
     "confirmed": 358,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 104,
     "ordered": true
    }
   },
   {
    "copy": 23,
    "kind": "deafen",
    "broken": false,
    "events": [
     {
      "member": "n3",
      "at": 10000,
      "for": 8265
     },
     {
      "member": "n1",
      "at": 28266,
      "for": 8182
     },
     {
      "member": "n1",
      "at": 46450,
      "for": 8162
     },
     {
      "member": "n1",
      "at": 64613,
      "for": 8082
     }
    ],
    "lock": {
     "confirmed": 261,
     "lost": 0,
     "overlaps": 36
    },
    "register": {
     "ops": 91,
     "ordered": true
    }
   },
   {
    "copy": 24,
    "kind": "cut",
    "broken": false,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 231
     },
     {
      "member": "n1",
      "at": 20232,
      "for": 146
     },
     {
      "member": "n3",
      "at": 30383,
      "for": 161
     },
     {
      "member": "n2",
      "at": 40545,
      "for": 156
     },
     {
      "member": "n2",
      "at": 50703,
      "for": 153
     },
     {
      "member": "n2",
      "at": 60860,
      "for": 155
     },
     {
      "member": "n2",
      "at": 71016,
      "for": 107
     }
    ],
    "lock": {
     "confirmed": 298,
     "lost": 0,
     "overlaps": 50
    },
    "register": {
     "ops": 102,
     "ordered": true
    }
   },
   {
    "copy": 25,
    "kind": "slow",
    "broken": true,
    "events": [
     {
      "member": "n3",
      "at": 10000,
      "for": 8107
     },
     {
      "member": "n2",
      "at": 28108,
      "for": 8379
     },
     {
      "member": "n2",
      "at": 46489,
      "for": 8074
     },
     {
      "member": "n3",
      "at": 64563,
      "for": 8126
     }
    ],
    "lock": {
     "confirmed": 271,
     "lost": 1,
     "overlaps": 1
    },
    "register": {
     "ops": 101,
     "ordered": true
    }
   },
   {
    "copy": 26,
    "kind": "clock",
    "broken": false,
    "events": [
     {
      "member": "n3",
      "at": 10000,
      "for": 8094
     },
     {
      "member": "n2",
      "at": 28095,
      "for": 8096
     },
     {
      "member": "n2",
      "at": 46191,
      "for": 8055
     },
     {
      "member": "n3",
      "at": 64247,
      "for": 8071
     }
    ],
    "lock": {
     "confirmed": 337,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 104,
     "ordered": true
    }
   },
   {
    "copy": 27,
    "kind": "diskfull",
    "broken": true,
    "events": [
     {
      "member": "n1",
      "at": 10001,
      "for": 46184
     },
     {
      "member": "n3",
      "at": 66186,
      "for": 36521
     }
    ],
    "lock": {
     "confirmed": 230,
     "lost": 1,
     "overlaps": 1
    },
    "register": {
     "ops": 115,
     "ordered": true
    }
   },
   {
    "copy": 28,
    "kind": "kill",
    "broken": true,
    "events": [
     {
      "member": "n1",
      "at": 10000,
      "for": 8096
     },
     {
      "member": "n2",
      "at": 28097,
      "for": 8079
     },
     {
      "member": "n2",
      "at": 46177,
      "for": 8058
     },
     {
      "member": "n1",
      "at": 64236,
      "for": 8052
     }
    ],
    "lock": {
     "confirmed": 182,
     "lost": 1,
     "overlaps": 1
    },
    "register": {
     "ops": 73,
     "ordered": true
    }
   },
   {
    "copy": 29,
    "kind": "blackout",
    "broken": false,
    "events": [
     {
      "member": "all",
      "at": 10001,
      "for": 13304
     },
     {
      "member": "all",
      "at": 33306,
      "for": 12043
     },
     {
      "member": "all",
      "at": 55349,
      "for": 11950
     },
     {
      "member": "all",
      "at": 77300,
      "for": 11896
     }
    ],
    "lock": {
     "confirmed": 109,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 56,
     "ordered": true
    }
   },
   {
    "copy": 30,
    "kind": "none",
    "broken": false,
    "events": [],
    "lock": {
     "confirmed": 349,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 102,
     "ordered": true
    }
   },
   {
    "copy": 31,
    "kind": "pause",
    "broken": true,
    "events": [
     {
      "member": "n1",
      "at": 10000,
      "for": 8042
     },
     {
      "member": "n1",
      "at": 28047,
      "for": 8034
     },
     {
      "member": "n2",
      "at": 46083,
      "for": 8054
     },
     {
      "member": "n3",
      "at": 64138,
      "for": 8036
     }
    ],
    "lock": {
     "confirmed": 212,
     "lost": 2,
     "overlaps": 2
    },
    "register": {
     "ops": 69,
     "ordered": true
    }
   },
   {
    "copy": 32,
    "kind": "crash",
    "broken": false,
    "events": [
     {
      "member": "n1",
      "at": 10000,
      "for": 12435
     },
     {
      "member": "n2",
      "at": 32435,
      "for": 10844
     },
     {
      "member": "n3",
      "at": 53279,
      "for": 11032
     },
     {
      "member": "n3",
      "at": 74311,
      "for": 10580
     }
    ],
    "lock": {
     "confirmed": 205,
     "lost": 0,
     "overlaps": 16
    },
    "register": {
     "ops": 82,
     "ordered": true
    }
   },
   {
    "copy": 33,
    "kind": "hibernate",
    "broken": true,
    "events": [
     {
      "member": "n1",
      "at": 10000,
      "for": 9237
     },
     {
      "member": "n3",
      "at": 29238,
      "for": 8562
     },
     {
      "member": "n2",
      "at": 47801,
      "for": 8518
     },
     {
      "member": "n3",
      "at": 66320,
      "for": 8483
     }
    ],
    "lock": {
     "confirmed": 206,
     "lost": 1,
     "overlaps": 1
    },
    "register": {
     "ops": 76,
     "ordered": true
    }
   },
   {
    "copy": 34,
    "kind": "shrink",
    "broken": false,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 8023
     },
     {
      "member": "n3",
      "at": 28023,
      "for": 8037
     },
     {
      "member": "n2",
      "at": 46061,
      "for": 8022
     },
     {
      "member": "n2",
      "at": 64083,
      "for": 8025
     }
    ],
    "lock": {
     "confirmed": 354,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 102,
     "ordered": true
    }
   },
   {
    "copy": 35,
    "kind": "isolate",
    "broken": false,
    "events": [
     {
      "member": "n3",
      "at": 10000,
      "for": 8113
     },
     {
      "member": "n2",
      "at": 28115,
      "for": 8133
     },
     {
      "member": "n1",
      "at": 46251,
      "for": 8123
     },
     {
      "member": "n1",
      "at": 64376,
      "for": 8097
     }
    ],
    "lock": {
     "confirmed": 159,
     "lost": 0,
     "overlaps": 17
    },
    "register": {
     "ops": 68,
     "ordered": true
    }
   },
   {
    "copy": 36,
    "kind": "deafen",
    "broken": true,
    "events": [
     {
      "member": "n3",
      "at": 10003,
      "for": 8134
     },
     {
      "member": "n1",
      "at": 28141,
      "for": 8124
     },
     {
      "member": "n3",
      "at": 46271,
      "for": 8121
     },
     {
      "member": "n1",
      "at": 64397,
      "for": 8132
     }
    ],
    "lock": {
     "confirmed": 278,
     "lost": 1,
     "overlaps": 37
    },
    "register": {
     "ops": 95,
     "ordered": true
    }
   }
  ],
  "replays": {
   "17": {
    "runs": 3,
    "again": 1
   },
   "18": {
    "runs": 3,
    "again": 1
   },
   "20": {
    "runs": 3,
    "again": 3
   },
   "25": {
    "runs": 3,
    "again": 2
   },
   "27": {
    "runs": 3,
    "again": 1
   },
   "28": {
    "runs": 3,
    "again": 1
   },
   "31": {
    "runs": 3,
    "again": 2
   },
   "33": {
    "runs": 3,
    "again": 3
   },
   "36": {
    "runs": 3,
    "again": 1
   }
  },
  "blames": [
   {
    "of": 17,
    "guilty": [
     {
      "member": "n1",
      "at": 10000,
      "for": 8000
     },
     {
      "member": "n3",
      "at": 28132,
      "for": 8000
     }
    ],
    "tests": [
     {
      "what": "no fault",
      "runs": 8,
      "broken": 0
     },
     {
      "what": "all its faults: isolate n1 at 10.0s for 8.0s, isolate n3 at 28.1s for 8.0s, isolate n3 at 46.2s for 8.0s, isolate n2 at 64.4s for 8.0s",
      "runs": 4,
      "broken": 3
     },
     {
      "what": "isolate n1 at 10.0s for 8.0s, isolate n3 at 28.1s for 8.0s",
      "runs": 4,
      "broken": 4
     },
     {
      "what": "isolate n1 at 10.0s for 8.0s",
      "runs": 4,
      "broken": 0
     },
     {
      "what": "isolate n3 at 28.1s for 8.0s",
      "runs": 4,
      "broken": 0
     },
     {
      "what": "fresh copies: isolate n1 at 10.0s for 8.0s, isolate n3 at 28.1s for 8.0s",
      "runs": 8,
      "broken": 7
     }
    ]
   }
  ]
 }
];
const WHY = [
 {
  "name": "112",
  "log": "https://github.com/UEddy/scry/blob/lab-out/lab/112-known-cause-all.sh.log",
  "what": "Eighteen clients write to a three-member secrets store through its standby, n2, while every connection of the active member, n1, is cut every 3 s.",
  "runs": 24,
  "base": 17,
  "links": [
   {
    "from": "c",
    "to": "n1",
    "broken": 16
   },
   {
    "from": "n1",
    "to": "c",
    "broken": 15
   },
   {
    "from": "n1",
    "to": "n2",
    "broken": 17
   },
   {
    "from": "n1",
    "to": "n3",
    "broken": 19
   },
   {
    "from": "n2",
    "to": "n1",
    "broken": 7
   },
   {
    "from": "n3",
    "to": "n1",
    "broken": 14
   }
  ],
  "second": {
   "runs": 48,
   "base": 35,
   "held": 21,
   "from": "n2",
   "to": "n1"
  },
  "said": "it takes what went from n2 to n1, within 250ms of the fault"
 }
];
