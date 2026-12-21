# Scry: build plan

Entry for the virtax hackathon. Entries close **2 January 2027, 23:59 CET**.

## What Scry is

Scry forks a whole running distributed system into many identical copies on virtax, breaks each copy in a different way, and shows which copies lose data.

The first system is a 3-node etcd cluster under load:

1. **Cut.** Pause all three machines together, capture a point of each, and resume. The three points are one consistent cut of the cluster.
2. **Fork.** Start N copies of the whole cluster from that cut. Each copy gets its own virtax network, so copies never see each other.
3. **Break.** Inject a different fault into each copy, using virtax itself: pause, crash (forced stop), live move under load, shrink (resize), hibernate then wake.
4. **Record.** A client in each copy runs a workload and records every operation with its start and end time.
5. **Check.** Check each history for lost or reordered writes: a linearizability check with Porcupine, a lost-update check for the lock workload, and cluster invariants (all members agree on `hashkv`, revision never goes backwards).
6. **Replay.** Start a failing copy again from the same cut, many times, and report how often the failure comes back.

virtax today snapshots one machine at a time. Scry makes the whole cluster the unit.

## What "done" looks like

- One command installs what it needs, runs a sweep, prints a report with measured numbers, and removes every machine, network, disk and point it made.
- The sweep finds the known etcd lock problem from Jepsen's etcd 3.4.3 report: with lease-based locks, pausing nodes loses confirmed updates (Jepsen saw about 18%).
- A failing copy replays from the same cut, with a measured repeat rate.
- The README says plainly what is new, what was measured, and what Scry does not do.
- A video of 3 minutes or less.

## Go-or-no-go gate: end of 24 December (Lagos time)

Both must pass before the rest is built:

1. **Copies work.** 20 copies of a loaded 3-node etcd cluster, started from one cut, each keep a leader and agree on `hashkv` within 5 seconds of starting.
2. **The bug shows.** The 3.4.3-style lock loss shows up at least once within one hour of runner time.

If neither way of keeping the members' addresses works by 23 December, say so and fall back to Postgres branching (one primary plus replicas, forked the same way).

## Findings so far (21 Dec)

- **Same addresses in every copy is refused.** In virtax's code (`cluster/src/apply.rs`, `range_free`), network ranges in the cluster's own address scope may not overlap, and a net's address is unique in that scope. Only networks connected to an EVPN fabric get a scope of their own. So each copy cannot keep the original three addresses on a plain virtax network.
- **Names work instead.** A net can be given a name other machines on the same network find it by (`--known-as eth0=n1`). Each copy's machines get the names `n1`, `n2`, `n3` on their own network. etcd's peer and client URLs use those names (`http://n1:2380`), so the cluster's stored member list is the same in every copy and in the original.
- **Forks keep running processes.** A machine started from a point carries on from that instant with a new address on the network it is given. etcd's peer connections to the old addresses fail and reconnect by name. etcd's peer transport uses 5-second read and write timeouts, which sets the floor for how fast a copy settles.
- **The free GitHub runner can host virtax.** Another public project installs virtax single-node on `ubuntu-26.04` runners (kernel 7.0, `/dev/kvm`). Whether a private repo's runner also exposes `/dev/kvm` is the first thing to test.

## How it is built

- **Language:** Go. One binary, `scry`. Porcupine and the etcd client are Go libraries.
- **virtax:** driven through `vx` with `--json`, on its public API only (virtax takes no outside changes). Calls that must be close together, such as pausing three machines, run in parallel.
- **Machines:** small OCI machines from a minimal image. The etcd binary and a start script are written in with `vx machine fs write`, so the version under test is a flag (3.4.3 for the lock problem, current 3.5 for the rest).
- **Client:** a client machine on each copy's network runs the workload and writes its history to a file that `scry` reads back with `vx machine fs read`.
- **Where it runs:** development and CI on GitHub Actions (`ubuntu-26.04`). Later a persistent Linux server with KVM for the demo and for judges, which needs Eddy's yes and account first.

## Parts, in order

1. CI probe: `/dev/kvm`, kernel, memory and disk on the private runner. Install virtax single-node.
2. A 3-node etcd cluster on one network, found by name, with a client.
3. The cut: pause all, capture all, resume. Measure how long the cluster is held still.
4. Fork one copy, then 20. Check leader and `hashkv` per copy.
5. Workloads: a register workload (put, get, compare-and-set) and the lock workload (lock, read, add, write, unlock).
6. Faults through virtax: pause, forced stop, live move, resize, hibernate and wake. One fault plan per copy, chosen by seed.
7. Checkers: Porcupine for the register workload, lost-update count for the lock workload, `hashkv` agreement and monotonic revision.
8. **Gate report (24 Dec).**
9. Cut checker: prove the cut is consistent. A writer counts up with confirmed writes before the cut; every copy must hold a value at least the last confirmed one and at most the last sent.
10. Identical-start check: every copy's `hashkv` at the cut revision matches every other copy's and the original's.
11. Replay: start a failing copy again from the same cut K times; report the repeat rate.
12. Numbers: time held still, time to 32 copies, memory shared between copies, sweep time. Measured on the run, printed in the report.
13. One command: `scry run` sets up, sweeps, reports, and cleans up every machine, network, disk and point, even when interrupted.
14. README, then the video.

## What the judges look for

Official criteria (virtax.dev/hackathon): what the entry does with virtax, how hard the problem is, how well it is built. Presentation and business are not judged. Judges may ask to see it run. The README must say what is new. Video of 3 minutes or less. It must run on the entrant's own Linux server with KVM and kernel 6.17 or newer.

What that means for Scry:

- A checker that shows the whole-cluster cut is correct, not just a claim.
- Proof that every copy starts identical.
- Honest, measured numbers, with limits stated plainly.
- A one-command install and run that cleans up after itself and reports metrics.
- Replay and the numbers are not optional.

## Limits to state plainly

- Not deterministic. Two runs of the same copy can differ; that is why replay reports a rate, not a yes or no. Antithesis-style deterministic replay is out of scope.
- Packets in flight at the cut are dropped. TCP and Raft treat that as loss, which they already handle.
- Clocks are set on wake and on fork. A copy's etcd may see a time jump; Scry must not report that as a bug.
- Partitions inside one copy are done inside the guest, since a virtax network does not split.

## Risks and fallbacks

| Risk | What we do |
| --- | --- |
| Private-repo runner has no `/dev/kvm` | Ask Eddy whether to make the repo public early, or move to a cloud server with nested virtualization (needs his yes). |
| Names do not resolve fast enough after a fork | Write `/etc/hosts` in each copy with `vx machine fs write`; Go re-reads it within 5 seconds. |
| ARP or MAC confusion after a fork | Each fork gets a new MAC; check the neighbour table in the first fork test. |
| A copy's etcd fails on its own after the clock jump | Run an unfaulted control copy in every sweep; a failure there is not counted as a bug. |
| Runner memory for 60+ machines | Small machines (256 to 512 MiB), memory shared through the point; measure and lower N if needed. |
| Lock loss too rare | Pause longer than the lease TTL, shorten the TTL, pause the client machine as well as the node. |
| Neither naming approach works by 23 Dec | Fall back to Postgres branching. |

## Schedule (Lagos time)

| Day | Work |
| --- | --- |
| Sun 21 Dec | Plan, repo layout, CI probe on the private runner, virtax install. |
| Mon 22 Dec | 3-node etcd by name, the cut, one fork. First numbers. |
| Tue 23 Dec | 20 forks, leader and `hashkv` check. Register and lock workloads with histories. |
| Wed 24 Dec | Faults, first checkers, lock-loss hunt. **Gate report by end of day.** |
| Thu 25 Dec | All five faults through virtax, one plan per copy by seed. |
| Fri 26 Dec | Porcupine checker, cut checker, identical-start check. |
| Sat 27 Dec | Replay with repeat rate. |
| Sun 28 Dec | Measured numbers in the report. |
| Mon 29 Dec | One-command run with full cleanup, even on interrupt. |
| Tue 30 Dec | Full run on the demo server, if Eddy has said yes to one. |
| Wed 31 Dec | README: what is new, numbers, limits. Video script. |
| Thu 1 Jan | Video, final checks, buffer. |
| Fri 2 Jan | Eddy submits before 23:59 CET. |

## Budget

GitHub Actions on a private repo: 2,000 free minutes a month. A full install plus experiment is about 30 to 45 minutes, so about 40 runs. Experiments are batched into as few runs as possible, and usage is checked as we go. No cloud server or paid service is created without Eddy's yes.

## Repo rules

- Commits authored as Eddy.
- One idea. Nothing bolted on.
- Private until Eddy says to make it public.
