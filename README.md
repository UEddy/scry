# Scry

**Fork a running cluster at one exact moment, break every copy a different way, and find which fault broke it, and when.**

Scry has found live faults in OpenBao and Vault, which many companies run. On OpenBao it named the link between members that matters most to the failure. Scry takes a running three-member cluster and its client at one consistent moment, holding only the traffic between the machines and never stopping the cluster. It checks that the moment is real, and starts many full copies of it as virtual machines. Each copy gets a different fault. Scry checks every write the cluster confirmed. For a copy that lost some, it narrows the loss down to the one fault, the member and the time that did it, then to the messages between members that matter most.

Failures like these often hide. A [study of 136 network-partitioning failures](https://www.usenix.org/conference/osdi18/presentation/alquraan) in 25 widely used distributed systems found 80% of them catastrophic, data loss the most common kind, and 90% silent, with no error or warning to the client. Three machines were enough to reproduce 83% of them, the size of cluster Scry copies. And since most give no error, Scry judges a copy by its data, not by what it reports.

[See every copy of one recorded run](https://ueddy.github.io/scry/), or [run it yourself](#run-it) with one command.

## What a run hands you

Not "copy 21 failed", but the cause. From [a recorded run](results/115-0.1.25/report.md) against etcd, where copy 21 lost 36 of the 182 lock adds it had confirmed:

```
0 of 12 broken   no fault
9 of 12 broken   all four of its faults
6 of 12 broken   fresh copies: hibernate n2 at 10.0s, hibernate n2 at 28.7s

Guilty: hibernate n2 at 10.0s for 8.0s, hibernate n2 at 28.7s for 8.0s
```

Neither hibernation alone broke copies often enough to name, and the two together did. Scry can then go one step further and name the messages between members that matter most to a failure ([below](#which-fault-and-why)). On OpenBao it named the link of six that matters most to [#4778](https://github.com/openbao/openbao/issues/4778).

## What it found

**OpenBao 2.7.4.** When a standby passes a write on to the active member and that connection breaks after the active has made it, the standby answers with a redirect, and the client sends the write again. A check-and-set is then refused although it was written. Reported as [#4778](https://github.com/openbao/openbao/issues/4778).

**Vault 2.2.3.** The same shape of fault: a standby forwards a write, the forward fails after the active member has run it, and the standby still answers the client with a redirect, so the write runs again. Reported as [#32262](https://github.com/hashicorp/vault/issues/32262); an outside pull request, [#32263](https://github.com/hashicorp/vault/pull/32263), proposes a fix.

Both match a pattern the same study sets out: a member forwards a write, the write runs, and its reply is lost. The client is then told that a write failed when it did not, or sends it again and it runs twice. The study is from 2018, and both versions above still carried it.

**etcd 3.4.3 locks.** Faults of every kind lose confirmed lock-protected updates: the lock's lease runs out while its holder is stalled. Control copies lose none, and copies started again from the same moment break again.

**NATS JetStream.** A power cut here drops memory and page cache, so a whole-cluster power cut is a real one. A three-server stream with three replicas, four publishers waiting for every acknowledgement, the cluster's power cut every 20 s for 3 s:

| JetStream | Copies with power cuts | Control copies |
|---|---|---|
| 2.12.1, default sync (`sync_interval` 2 min) | lost confirmed messages; in most copies the stream could not be read back | none lost |
| 2.12.1, `sync_interval: always` | none of 6 lost any | none lost |
| 2.10.22 | 6 of 6 lost every one | none lost |

This is the finding of [Jepsen's NATS 2.12.1 analysis](https://jepsen.io/analyses/nats-2.12.1), that JetStream acknowledges writes it has not yet put on disk, found again on plain virtual machines, with the one-line setting shown clean beside it.

## Which fault, and why

**Blame.** A broken copy is started again from the same moment with only some of its faults, until no fault can be dropped. A set gets more copies while its count is in doubt, and the set found is tried again on fresh copies before Scry names it.

**Why.** For the fault found, Scry holds back, one at a time, what one member sends another in a short window after the fault, and starts fresh copies each way. A link is named only if copies that never saw it break less often, on fresh copies alone, at 5% shared among every link looked at again.

**A known cause, found.** Eighteen clients wrote to a three-member secrets store through its standby, n2, while every connection of the active member, n1, was cut every 3 seconds. Blame named no single cut, because no one cut broke the copy alone, so the why step worked on all eleven cuts together. With nothing held back, 17 of 24 copies broke. Holding back each of the six links between members in turn, only one lowered that: n2 to n1, 7 of 24. On 48 fresh copies it held up, 35 broken without the hold and 21 with it:

```
it takes what went from n2 to n1, within 250ms of the fault
```

That is the path the fault lives on: a write passed from the standby to the active member ([OpenBao #4778](https://github.com/openbao/openbao/issues/4778)).

**How sure.** Copies of one moment drift apart, and some break with no fault at all, so naming a fault or a link is a statistical claim. Scry runs blame and the why step against made-up systems whose cause is known, thousands of times, as part of its tests (`go test ./cmd/scry -run Power -v`). With the cause on one link of twelve:

| copies a link | broken without the hold | with it | cause named | wrong link named |
|---|---|---|---|---|
| 16 | 50% | 5% | 96 of 100 | 0 of 100 |
| 24 | 50% | 20% | 63 of 100 | 0 of 100 |
| 24 | 30% | 5% | 68 of 100 | 0 of 100 |
| 32 | 50% | 5% | 100 of 100 | 1 of 100 |

When no link matters at all, it names one 1 to 2 times in 300. The checkers are tested the same way. Given 3,000 random histories that are legal by construction, the register check called none of them broken, and with one stale read planted in each of 1,000 others it caught every one. The moment check never failed any of 1,112 made-up moments taken at one instant, and caught 887 of the 888 that were not.

## One moment, checked

A copy is only worth testing if its moment is real: no machine may hold a message its sender had not yet sent. Scry checks this in every copy, byte for byte.

Every connection between machines passes through a small relay at both ends. The member listens on loopback only, and the relay counts every byte it passes on, per connection, each way. To take the moment, Scry:

1. tells every relay to hold, so nothing more is passed on and the counts freeze,
2. captures all four machines; to take each snapshot virtax stops that machine for an instant and starts it again, so the machines are never all stopped together,
3. watches virtax's guest module, which counts every resume: once each machine has resumed from its own capture, the four points name one instant,
4. lets the relays go, so the traffic between the machines flows again while virtax stores the points in the background.

Scry never pauses the machines itself; only the traffic between them waits, and only until the last machine is back from its capture. A copy wakes up still holding, exactly as it was captured. Its relays keep their counts, reconnect to the copy's machines and pass traffic again. Scry then reads the counts of all four machines and compares both ends of every connection: a listener must never have received more than its dialer sent.

| | Copies checked | Connections compared | Bytes compared | Inconsistent |
|---|---|---|---|---|
| Checked moment, light load | 20 | 440 | 12.0 MB | 0 |
| Checked moment, 4 writers of 32 KiB values throughout | 20 | 500 | 1.10 GB | 0 |
| Plain capture (pause, capture, resume at once), same writers, 3 runs | 60 | 1,608 | 4.1 GB | caught in 1 run of 3 |

The two checked-moment rows are runs [115](results/115-0.1.25) and [073-checked-cut-3](results/073-checked-cut-3), both on the no-pause default; `scry verify results/073-checked-cut-3/report.json` re-derives the heavy row. The plain-capture row is the same heavy load taken the unsafe way, with `--unsafe-cut`. That plain capture is what most people would write first. Under load it can disagree with itself: in one run a member had received 335 bytes on a connection whose other end had sent only 167. The check caught it. The checked moment never had one.

Every copy also starts with the same data: 1,000 keys are written and the revision noted before the moment. After the copies settle, every member of the original and of every copy returns the same hash at that revision.

The counts also say where each stream stopped, so connections carry on through the fork. When a copy wakes, both ends of each connection say how far they got, each sends again what the other has not had, and the stream goes on. The database never sees the connection break.

`scry verify <report.json>` re-derives a run's moment-check figures from its own report: whether any machine was paused, how long the traffic was held, which moments checked out, the bytes caught in flight, and whether the copies agreed on the data at the moment. It does not re-derive the blame, NATS, power-cut or forking tables, whose numbers come from the runs named beside them. For example, `scry verify results/116-etcd-3.4.3/report.json`.

## Many faults

| Fault | How |
|---|---|
| pause | pause the machine, resume it |
| power cut | stop the machine by force and start it: memory and page cache are gone |
| hibernate | hibernate the machine, wake it |
| shrink | halve the machine's memory while it runs, then give it back |
| kill | kill the server process; its kernel and page cache stay |
| isolate | the member's relay drops every connection to and from it |
| cut | every connection the member has is broken at once; new ones may start straight away |
| deafen | one way: nothing gets in, it can still dial out |
| slow | the relay adds 200 ms to everything |
| clock | the member's clock jumps 30 s back |
| full disk | the member's disk is filled, then emptied |

Each copy gets its own seeded schedule. Control copies get none, and must lose nothing. A broken copy is started again from the same moment with the same faults, to see whether it breaks again.

## Forking beats booting at every size

Time until the cluster answers a linearizable read at the state of the moment, median, one copy at a time:

| data | boot a cluster and write it | start a copy | faster |
| --- | --- | --- | --- |
| 0 MiB | 8.0 s | 2.4 s | 3.4x |
| 100 MiB | 29.1 s | 2.2 s | 13x |
| 200 MiB | 55.8 s | 0.9 s | 60x |
| 400 MiB | 88.5 s | 13.6 s | 6.5x |

At 400 MiB a copy's members stall while their memory comes back, and they elect a new leader.

## What's new

What is new here is the checked moment. Scry holds all the traffic between the machines at a counting relay, lets it go on virtax's guest resume-count, and then confirms byte for byte, at both ends of every connection, that the moment is real, so an inconsistent cut is caught rather than tested (the plain-capture row above shows the check catching one). The held traffic costs about a second, around 1.1 s at the median over 40 cuts, cheap enough to run a whole fault sweep over. Scry forks the running cluster at one such checked instant into many live virtual-machine copies, breaks each a different way, and names the fault, the member, the time and the message link behind a lost write. It found a real fault in OpenBao this way, reported as [#4778](https://github.com/openbao/openbao/issues/4778); the same shape of fault in Vault is reported as [#32262](https://github.com/hashicorp/vault/issues/32262).

## Built on virtax

Scry runs on virtax and leans on what only a platform at that level can give it:

- **One instant, captured and restored.** `machine capture` fixes a running machine, disk and memory, as a point; `disk copy` and `machine create` start fresh copies from it. The fork is copy-on-write, so a copy starts far faster than booting a fresh cluster of the same size (the table above); at 400 MiB the gap narrows as a copy's members stall while their memory comes back.
- **A guest module that counts resumes.** To snapshot a machine virtax stops it for an instant and starts it again, and its guest module counts each resume. That count is how Scry knows every machine is back without pausing any of them itself, so the moment holds only the traffic between them. It is the difference between about a second of held traffic and keeping every machine paused through the whole capture, the way Scry's own `--pause-cut` still does, at about 2 s.
- **Live faults on a running copy.** `machine pause`, a forced stop and start, `machine hibernate`, and shrinking a machine's memory while it runs give the sweep real power cuts and stalls, not injected errors.
- **A real network between copies.** When more than one worker is free, each copy's members start on different workers (`machine move`), so the cut and the copy cross the network, not a loopback.
- **Reading a stopped copy.** `machine fs read` pulls each member's recorded history out of a copy for the checkers, without booting it.

The moment was the hard part. Four snapshots taken one after another are not one instant: under load the copies disagree with themselves, and the cut check catches exactly that (the plain-capture row above). Holding only the traffic, and letting it go on the guest resume-count while virtax stores the points, is what makes a moment that checks out every time at about a second of held traffic rather than keeping the machines paused throughout.

## Limits

- **Not deterministic.** Copies of one moment drift apart, so every result is a rate with an interval.
- **Taking the moment holds the traffic between the machines, not the machines themselves.** No machine is paused by Scry; virtax stops each one only for the instant it snapshots it. The held traffic waits until every machine is back. Over a benchmark of 40 cuts on a 4-CPU runner (20 under four writers of 32 KiB values, 20 light), it was held about 1.1 s at the median and up to 1.6 s, and every one of the 40 was a consistent moment. Under a heavier write load the longest hold in any recorded run was about 1.8 s, and it too was a consistent no-pause moment; the hold tracks how loaded the host is. `--pause-cut` instead keeps every machine paused through the whole capture, the way Scry first did, at about 2 s.
- **Almost nothing is in flight at the moment.** Scry holds the traffic between the machines before it captures them, so across the recorded runs the bytes caught in flight were 0 in most and at most 2.6 KB, against up to a gigabyte relayed. The relay carries those on to the copies where it can, and TCP and Raft recover the rest; either way the moment check counts them.
- **Clocks move.** A copy's clock is set when it starts.
- **Copies have new addresses**, so copies find each other by name.
- **The relay is in the path.** It never reads or changes the bytes.

## Run it

On a spare Linux server with KVM, kernel 6.17 or newer and passwordless sudo, this installs the platform as a one-host cluster, builds Scry and runs a small version of the recorded run. Once the platform is installed, the run took 7.5 minutes on a 4-CPU, 16 GiB runner; the first time, the install comes on top. With `BLAME=1` it also names the faults behind one broken copy, which took 34 minutes there:

```sh
git clone https://github.com/UEddy/scry && cd scry && ./try.sh
```

It removes every machine, capture, disk and network it made, and leaves the report in `try-out/run/report.md`. For a full run, `ci/server-run.sh` takes the same steps with Scry's defaults. `--target nats`, `--target rqlite`, `--target openbao` or `--target vault` runs another store in place of etcd.

Every run's own report is in [`results/`](results), unedited, with the full logs on the `lab-out` branch.
