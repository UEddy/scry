// Written by docs/build.py from Scry's report.json files.
const RUNS = [
 {
  "name": "tmp",
  "started": "2026-12-26T11:25:49Z",
  "store": "etcd-v3.4.3",
  "duration": 80000,
  "cut": {
   "capture": 8,
   "held": 41,
   "connections": 23,
   "bytes": 481841,
   "ok": true
  },
  "settle": {
   "copies": 20,
   "within": 15,
   "within_ms": 5000,
   "p50": 1915,
   "kept_leader": 18
  },
  "boot_ms": 6443,
  "copies": [
   {
    "copy": 21,
    "kind": "hibernate",
    "broken": true,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 8274
     },
     {
      "member": "n2",
      "at": 28275,
      "for": 8268
     },
     {
      "member": "n2",
      "at": 46543,
      "for": 8295
     },
     {
      "member": "n3",
      "at": 64839,
      "for": 8257
     }
    ],
    "lock": {
     "confirmed": 284,
     "lost": 45,
     "overlaps": 86
    },
    "register": {
     "ops": 81,
     "ordered": true
    }
   },
   {
    "copy": 22,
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
    "copy": 23,
    "kind": "pause",
    "broken": false,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 8036
     },
     {
      "member": "n1",
      "at": 28041,
      "for": 8037
     },
     {
      "member": "n1",
      "at": 46085,
      "for": 8038
     },
     {
      "member": "n3",
      "at": 64128,
      "for": 8033
     }
    ],
    "lock": {
     "confirmed": 208,
     "lost": 0,
     "overlaps": 72
    },
    "register": {
     "ops": 73,
     "ordered": true
    }
   },
   {
    "copy": 24,
    "kind": "crash",
    "broken": true,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 9406
     },
     {
      "member": "n3",
      "at": 29407,
      "for": 9396
     },
     {
      "member": "n1",
      "at": 48805,
      "for": 9409
     },
     {
      "member": "n1",
      "at": 68216,
      "for": 9372
     }
    ],
    "lock": {
     "confirmed": 257,
     "lost": 1,
     "overlaps": 1
    },
    "register": {
     "ops": 83,
     "ordered": true
    }
   },
   {
    "copy": 25,
    "kind": "none",
    "broken": false,
    "events": [],
    "lock": {
     "confirmed": 364,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 102,
     "ordered": true
    }
   },
   {
    "copy": 26,
    "kind": "pause",
    "broken": true,
    "events": [
     {
      "member": "n1",
      "at": 10008,
      "for": 8036
     },
     {
      "member": "n3",
      "at": 28052,
      "for": 8030
     },
     {
      "member": "n3",
      "at": 46088,
      "for": 8038
     },
     {
      "member": "n2",
      "at": 64131,
      "for": 8027
     }
    ],
    "lock": {
     "confirmed": 223,
     "lost": 1,
     "overlaps": 1
    },
    "register": {
     "ops": 71,
     "ordered": true
    }
   },
   {
    "copy": 27,
    "kind": "crash",
    "broken": true,
    "events": [
     {
      "member": "n3",
      "at": 10000,
      "for": 9296
     },
     {
      "member": "n1",
      "at": 29297,
      "for": 9295
     },
     {
      "member": "n1",
      "at": 48594,
      "for": 9336
     },
     {
      "member": "n1",
      "at": 67932,
      "for": 9374
     }
    ],
    "lock": {
     "confirmed": 242,
     "lost": 1,
     "overlaps": 1
    },
    "register": {
     "ops": 76,
     "ordered": true
    }
   },
   {
    "copy": 28,
    "kind": "hibernate",
    "broken": true,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 8325
     },
     {
      "member": "n1",
      "at": 28326,
      "for": 8222
     },
     {
      "member": "n3",
      "at": 46549,
      "for": 8240
     },
     {
      "member": "n2",
      "at": 64790,
      "for": 8285
     }
    ],
    "lock": {
     "confirmed": 205,
     "lost": 2,
     "overlaps": 2
    },
    "register": {
     "ops": 62,
     "ordered": true
    }
   }
  ],
  "replays": {
   "21": {
    "runs": 2,
    "again": 1
   },
   "24": {
    "runs": 2,
    "again": 1
   },
   "26": {
    "runs": 2,
    "again": 2
   },
   "27": {
    "runs": 2,
    "again": 1
   },
   "28": {
    "runs": 2,
    "again": 2
   }
  },
  "blames": [
   {
    "of": 21,
    "guilty": [
     {
      "member": "n2",
      "at": 28275,
      "for": 8000
     }
    ],
    "tests": [
     {
      "what": "no fault",
      "runs": 12,
      "broken": 0
     },
     {
      "what": "all its faults: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.3s for 8.0s, hibernate n2 at 46.5s for 8.0s, hibernate n3 at 64.8s for 8.0s",
      "runs": 6,
      "broken": 6
     },
     {
      "what": "hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.3s for 8.0s",
      "runs": 6,
      "broken": 5
     },
     {
      "what": "hibernate n2 at 10.0s for 8.0s",
      "runs": 6,
      "broken": 1
     },
     {
      "what": "hibernate n2 at 28.3s for 8.0s",
      "runs": 6,
      "broken": 5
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
