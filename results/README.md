# Results

Each folder is one run's own `report.md` and `report.json`, as Scry wrote them, unedited. The full logs of every run, kept as they ran, are on the `lab-out` branch under the same number (`lab/NNN-*.sh.log`).

All runs were on one machine with 4 processors and 15 GiB of memory, with three-member clusters in nested virtual machines.

| Run | Date (UTC) | What it shows |
|---|---|---|
| [115](115-0.1.25/report.md) | 28 Dec | The full run on the platform's 0.1.25: 20 of 20 moments checked clean, every member of every copy started with the same data, 12 of 20 settled within 5 s; 5 of 6 fault copies lost confirmed lock updates; the 2 no-fault copies, and 12 more that blame started, lost none; blame names two hibernations of n2 together |
| [030](030-first-full-run/report.md) | 21 Dec | The first full run, etcd 3.4.3: 20 of 20 copies settled within 5 s (median 1.3 s), every one kept the original's leader; 5 of 6 fault copies lost confirmed lock updates, both no-fault copies none; replays from the same cut broke again |
| [031](031-thirty-two-copies/report.md) | 21 Dec | 32 copies of one cut: 31 settled within 5 s, all 32 kept the leader, 99 members agreed on their data at the cut |
| [073](073-checked-cut-1/report.md) ×3 | 24 Dec | The checked cut, three runs: in 60 of 60 copies no machine had received a byte its peer had not yet sent (1,520 connections, about 3 GB compared) |
| [073 control](073-early-release-control/report.md) | 24 Dec | Letting traffic go early: the byte check still passes, but the copies' data at the cut no longer agrees, so `scry verify` reports this one as failing — as it should, since that disagreement is exactly what waiting for every machine's resume prevents |
| [081](081-blame/report.md) | 24 Dec | Blame: of copy 2's four pauses, the ones that break it, with every set tried and its count |
| [075](075-etcd-3.6.18/report.md) | 24 Dec | etcd 3.6.18 under faults: 6 of 12 copies broken, the no-fault copy not |
| [062](062-nats-2.12.1/report.md), [076](076-nats-2.15.4/report.md) | 24 Dec | NATS 2.12.1 and 2.15.4: no copy broken |
| [085](085-rqlite-linearizable/report.md) | 24 Dec | rqlite 10.10.2 with linearizable reads, faults in pairs: no copy broken |

How sure blame and the why step are, measured on a made-up system with a known cause: run `go test ./cmd/scry -run 'Power' -v`.
