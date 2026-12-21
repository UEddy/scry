# Scry: build plan

Deadline: **2 January 2027, 23:59 CET**.

Names used here: "the platform" is the VM platform Scry runs on (machines, disks, networks, and points: captures of a running machine). "The store" is the replicated key-value store under test. "The lock study" is a published study that found lease-based locks in the store lose about 18% of confirmed updates when nodes stall.

## What Scry is

Scry copies a whole running distributed system into many identical copies, breaks each copy in a different way, and shows which copies lose data.

The first system is a 3-node store cluster under load:

1. **Cut.** Pause all three machines together, capture a point of each, and resume. The three points are one consistent cut of the cluster.
2. **Copy.** Start N copies of the whole cluster from that cut, each on its own network, so copies never see each other.
3. **Break.** A different fault in each copy, done through the platform itself: pause, forced stop, live move under load, resize, hibernate then wake.
4. **Record.** A client in each copy runs a workload and records every operation with its start and end time.
5. **Check.** Check each history: do the register operations fit one order, are confirmed lock-protected updates lost, do all members agree on the data, does the revision ever go backwards.
6. **Replay.** Start a failing copy again from the same cut, many times, and report how often the failure comes back.

The platform today captures one machine at a time. Scry makes the whole cluster the unit.

## What "done" looks like

- One command sets up, runs a sweep, prints a report with measured numbers, and removes every machine, network, disk and point it made.
- The sweep shows the lock study's problem: pausing nodes loses confirmed lock-protected updates.
- A failing copy replays from the same cut, with a measured repeat rate.
- The README says plainly what is new, what was measured, and what Scry does not do.
- A video of 3 minutes or less.

## Go-or-no-go gate: end of 24 December (Lagos time)

1. **Copies work.** 20 copies of a loaded 3-node cluster, started from one cut, each keep a leader and agree on their data hash within 5 seconds of starting.
2. **The bug shows.** The lock problem shows up at least once within one hour of runner time.

If copies can't find each other by 23 December, fall back to copying a single-primary database with replicas the same way.

## Findings so far

- A copy can't keep the original machines' addresses on a plain network: ranges may not overlap and each address is unique across the platform. So each copy's machines get the same **names** (`n1`, `n2`, `n3`) on their own network, and the store's member URLs use those names. The member list is then the same in every copy.
- A machine started from a point carries on from that instant with a new address. Peer connections to old addresses fail and reconnect by name; the store's 5-second peer timeouts set the floor for how fast a copy settles.
- Local test (three store processes, SIGSTOP as the pause): the lock workload shows two clients holding the lock at once many times per minute. Lost updates need the write to land late, which the next tests target.

## How it is built

- Go, one binary: `scry`. The same binary runs the client inside a machine.
- The platform is driven through its command line with JSON output, on its public API only.
- Machines are small OCI machines; the store's binary and a start script are written in, so the version under test is a flag.
- A client machine on each copy's network runs the workload; `scry` reads its history back.
- Development and CI on GitHub Actions. A persistent demo server later, only with Eddy's yes.

## Parts, in order

1. CI: KVM, kernel, memory and disk on the runner; install the platform single-node.
2. A 3-node store cluster on one network, found by name, with a client.
3. The cut: pause all, capture all, resume. Measure how long the cluster is held still.
4. One copy, then 20. Check leader and data hash per copy.
5. Workloads: register (get, put, compare-and-set) and lock (lock, read, add, write, unlock).
6. Faults through the platform, one plan per copy by seed.
7. Checkers: register order, lost updates, hash agreement, monotonic revision.
8. **Gate report (24 Dec).**
9. Cut checker: a writer counts up with confirmed writes before the cut; every copy must hold a value at least the last confirmed and at most the last sent.
10. Identical-start check: every copy's hash at the cut revision matches every other copy's and the original's.
11. Replay with repeat rate.
12. Numbers: time held still, time to 32 copies, memory shared between copies, sweep time.
13. One command with full cleanup, even when interrupted.
14. README, then the video.

## Must-haves

- A checker that shows the cut is correct, not just a claim.
- Proof every copy starts identical.
- Honest, measured numbers, limits stated plainly.
- One-command setup and run that cleans up and reports metrics.
- Replay and numbers are not optional.

## Limits to state plainly

- Not deterministic; replay reports a rate.
- Packets in flight at the cut are dropped; TCP and Raft treat that as loss.
- Clocks are set on wake and on copy; a time jump must not be reported as a bug.
- Partitions inside one copy are done inside the guest.

## Risks and fallbacks

| Risk | What we do |
| --- | --- |
| Names resolve slowly after a copy | Write `/etc/hosts` in each copy; Go re-reads it within 5 seconds. |
| ARP or MAC confusion after a copy | Check the neighbour table in the first test. |
| A copy fails on its own after the clock jump | An unfaulted control copy in every sweep. |
| Runner memory for 60+ machines | Small machines, memory shared through the point; lower N if needed. |
| Lock loss too rare | Longer pauses than the lease TTL, work done while holding the lock, pause client machines too. |
| Single host can't live-move | Live move needs two workers; run it on a two-host setup or drop it from the CI sweep. |

## Schedule (Lagos time)

| Day | Work |
| --- | --- |
| Sun 21 Dec | Plan, CI setup, workloads and checkers. |
| Mon 22 Dec | 3-node cluster by name, the cut, one copy. First numbers. |
| Tue 23 Dec | 20 copies, leader and hash check, workloads in machines. |
| Wed 24 Dec | Faults, lock-loss hunt. **Gate report.** |
| Thu 25 Dec | All faults, one plan per copy by seed. |
| Fri 26 Dec | Order checker, cut checker, identical-start check. |
| Sat 27 Dec | Replay with repeat rate. |
| Sun 28 Dec | Measured numbers in the report. |
| Mon 29 Dec | One-command run with full cleanup. |
| Tue 30 Dec | Full run on the demo server, if approved. |
| Wed 31 Dec | README and video script. |
| Thu 1 Jan | Video, final checks, buffer. |
| Fri 2 Jan | Eddy submits. |
