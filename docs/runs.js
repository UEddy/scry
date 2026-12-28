// Written by docs/build.py from Scry's report.json files.
const RUNS = [
 {
  "name": "115-0.1.25",
  "started": "2026-12-28T09:15:47Z",
  "store": "etcd-v3.4.3",
  "duration": 80000,
  "cut": {
   "capture": 8,
   "held": 36,
   "connections": 22,
   "bytes": 599838,
   "ok": true
  },
  "settle": {
   "copies": 20,
   "within": 12,
   "within_ms": 5000,
   "p50": 4251,
   "kept_leader": 13
  },
  "boot_ms": 6299,
  "copies": [
   {
    "copy": 21,
    "kind": "hibernate",
    "broken": true,
    "events": [
     {
      "member": "n2",
      "at": 10008,
      "for": 8653
     },
     {
      "member": "n2",
      "at": 28669,
      "for": 8616
     },
     {
      "member": "n2",
      "at": 47285,
      "for": 8689
     },
     {
      "member": "n3",
      "at": 65975,
      "for": 8645
     }
    ],
    "lock": {
     "confirmed": 182,
     "lost": 36,
     "overlaps": 39
    },
    "register": {
     "ops": 74,
     "ordered": true
    }
   },
   {
    "copy": 22,
    "kind": "pause",
    "broken": true,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 8058
     },
     {
      "member": "n1",
      "at": 28059,
      "for": 8158
     },
     {
      "member": "n1",
      "at": 46223,
      "for": 8054
     },
     {
      "member": "n3",
      "at": 64281,
      "for": 8051
     }
    ],
    "lock": {
     "confirmed": 161,
     "lost": 2,
     "overlaps": 2
    },
    "register": {
     "ops": 75,
     "ordered": true
    }
   },
   {
    "copy": 23,
    "kind": "none",
    "broken": false,
    "events": [],
    "lock": {
     "confirmed": 249,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 94,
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
      "for": 10254
     },
     {
      "member": "n3",
      "at": 30255,
      "for": 9940
     },
     {
      "member": "n1",
      "at": 50197,
      "for": 10093
     },
     {
      "member": "n1",
      "at": 70293,
      "for": 10213
     }
    ],
    "lock": {
     "confirmed": 185,
     "lost": 1,
     "overlaps": 32
    },
    "register": {
     "ops": 78,
     "ordered": true
    }
   },
   {
    "copy": 25,
    "kind": "none",
    "broken": false,
    "events": [],
    "lock": {
     "confirmed": 268,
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
      "at": 10007,
      "for": 8051
     },
     {
      "member": "n3",
      "at": 28064,
      "for": 8101
     },
     {
      "member": "n3",
      "at": 46169,
      "for": 8048
     },
     {
      "member": "n2",
      "at": 64219,
      "for": 8062
     }
    ],
    "lock": {
     "confirmed": 197,
     "lost": 1,
     "overlaps": 55
    },
    "register": {
     "ops": 84,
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
      "for": 10195
     },
     {
      "member": "n1",
      "at": 30195,
      "for": 10071
     },
     {
      "member": "n1",
      "at": 50269,
      "for": 10100
     },
     {
      "member": "n1",
      "at": 70373,
      "for": 9996
     }
    ],
    "lock": {
     "confirmed": 179,
     "lost": 5,
     "overlaps": 7
    },
    "register": {
     "ops": 70,
     "ordered": true
    }
   },
   {
    "copy": 28,
    "kind": "hibernate",
    "broken": false,
    "events": [
     {
      "member": "n2",
      "at": 10000,
      "for": 8607
     },
     {
      "member": "n1",
      "at": 28608,
      "for": 8579
     },
     {
      "member": "n3",
      "at": 47188,
      "for": 8599
     },
     {
      "member": "n2",
      "at": 65789,
      "for": 8583
     }
    ],
    "lock": {
     "confirmed": 154,
     "lost": 0,
     "overlaps": 0
    },
    "register": {
     "ops": 58,
     "ordered": true
    }
   }
  ],
  "replays": {
   "21": {
    "runs": 2,
    "again": 1
   },
   "22": {
    "runs": 2,
    "again": 1
   },
   "24": {
    "runs": 2,
    "again": 2
   },
   "26": {
    "runs": 2,
    "again": 2
   },
   "27": {
    "runs": 2,
    "again": 0
   }
  },
  "blames": [
   {
    "of": 21,
    "guilty": [
     {
      "member": "n2",
      "at": 10008,
      "for": 8000
     },
     {
      "member": "n2",
      "at": 28669,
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
      "what": "all its faults: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s, hibernate n2 at 47.3s for 8.0s, hibernate n3 at 66.0s for 8.0s",
      "runs": 12,
      "broken": 9
     },
     {
      "what": "hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s",
      "runs": 12,
      "broken": 5
     },
     {
      "what": "hibernate n2 at 10.0s for 8.0s",
      "runs": 18,
      "broken": 5
     },
     {
      "what": "hibernate n2 at 28.7s for 8.0s",
      "runs": 6,
      "broken": 0
     },
     {
      "what": "fresh copies: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s",
      "runs": 12,
      "broken": 6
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
