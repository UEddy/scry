package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/UEddy/scry/internal/cluster"
	"github.com/UEddy/scry/internal/fault"
	"github.com/UEddy/scry/internal/plat"
)

// options for one whole run.
type options struct {
	Store, Self, Extra, Memory     string
	Bulk, Blame, BlameRuns, WarmMB int
	Tail                           time.Duration
	LoadThink                      time.Duration
	Settle, SettleParallel         int
	Within, Window                 time.Duration
	Sweep, SweepParallel, Replay   int
	Faults                         []string
	allFaults                      bool
	KV                             bool
	ReadLevel                      string
	Why                            bool
	WhyWindow                      time.Duration
	WhyRuns                        int
	WhyChannels                    bool
	RegProcs                       int
	RegVia                         string
	FaultMembers                   string
	Duration, Every, For, Hold, Op time.Duration
	TTL                            int
	Seed                           int64
	Out                            string
	Keep                           bool
}

type settleReport struct {
	Copies     int          `json:"copies"`
	Passed     int          `json:"settled_within"`
	WithinMS   int64        `json:"within_ms"`
	KeptLeader int          `json:"kept_leader"`
	SettledP50 int64        `json:"settled_p50_ms"`
	SettledMax int64        `json:"settled_max_ms"`
	StartedMS  int64        `json:"all_started_ms"`
	Identical  *identity    `json:"identical,omitempty"`
	CutChecked int          `json:"cut_checked"` // copies whose points' byte counts were compared
	CutOK      int          `json:"cut_ok"`
	CutPairs   int          `json:"cut_pairs"`
	CutBytes   int64        `json:"cut_bytes"`
	CutLost    int64        `json:"cut_in_flight_bytes"`
	ReadyP50   int64        `json:"ready_p50_ms"` // from start of a copy's machines until it answered a read
	CarryAtCut int          `json:"carry_at_cut"` // connections between machines open at the cut, over every copy
	CarryKept  int          `json:"carry_kept"`
	CarryEnded int          `json:"carry_ended"`
	CarryNew   int          `json:"carry_new"`
	Resent     int64        `json:"carry_resent_bytes"`
	MemoryNom  int64        `json:"memory_given_bytes"` // what the copies' machines were given
	MemoryUsed int64        `json:"memory_used_bytes"`  // what the host lost while they ran
	Results    []copyResult `json:"results"`
}

type runReport struct {
	Started string         `json:"started"`
	Options options        `json:"options"`
	Workers []string       `json:"workers"`
	Origin  probeAnswer    `json:"origin"`
	PreCut  int64          `json:"pre_cut_revision"`
	Cut     *cluster.Cut   `json:"cut"`
	Settle  *settleReport  `json:"settle,omitempty"`
	Copies  []copyRun      `json:"sweep,omitempty"`
	Replays []replayResult `json:"replays,omitempty"`
	Blames  []blameResult  `json:"blames,omitempty"`
	BootMS  int64          `json:"boot_ms"`  // making the original cluster until it was healthy
	WarmMS  int64          `json:"warm_ms"`  // writing --warm-mb into it
	ReachMS int64          `json:"reach_ms"` // from nothing to the state the cut is taken of
	Cleanup string         `json:"cleanup"`
	Error   string         `json:"error,omitempty"`
}

const defaultStoreFlags = "--heartbeat-interval=300 --election-timeout=3000"

func runFlags(fs *flag.FlagSet) (*options, *string, *string) {
	o := &options{}
	version := fs.String("store-version", "v3.4.3", "store release to fetch, when --store is not given")
	fs.StringVar(&o.Store, "store", "", "the store's server binary; fetched by --store-version, unless given")
	fs.StringVar(&o.Self, "self", "", "the scry binary for the machines; this one, unless given")
	fs.StringVar(&o.Extra, "store-flags", defaultStoreFlags, "more flags for the store's server (for nats: lines for its jetstream config, such as \"sync_interval: always\")")
	fs.StringVar(&o.Memory, "memory", "256M", "memory per machine")
	fs.DurationVar(&o.LoadThink, "load-think", 2*time.Second, "pause between operations of the load that runs through the cut")
	fs.IntVar(&o.Settle, "settle", -1, "copies started to check that each settles (-1: five per host CPU, at most 20; 0: skip)")
	fs.IntVar(&o.SettleParallel, "settle-parallel", -1, "of those, how many start at once (-1: one per host CPU, at most 4)")
	fs.DurationVar(&o.Within, "within", 5*time.Second, "time a copy has to settle")
	fs.DurationVar(&o.Window, "window", 30*time.Second, "how long to watch a copy that has not settled")
	fs.IntVar(&o.Sweep, "sweep", -1, "copies broken each their own way (-1: two per host CPU, at most 8; 0: skip)")
	fs.IntVar(&o.SweepParallel, "sweep-parallel", -1, "of those, how many run at once (-1: all of them)")
	fs.IntVar(&o.Replay, "replay", 4, "times each failing copy is started again from the same cut")
	faults := fs.String("faults", "none,pause,crash,hibernate", "fault kinds, given to the sweep's copies in turn, or all")
	fs.DurationVar(&o.Duration, "duration", 80*time.Second, "how long each sweep copy runs under faults")
	fs.DurationVar(&o.Every, "every", 10*time.Second, "time between faults")
	fs.DurationVar(&o.For, "for", 8*time.Second, "how long each fault lasts")
	fs.IntVar(&o.TTL, "ttl", 5, "lock lease in seconds")
	fs.DurationVar(&o.Hold, "hold", 200*time.Millisecond, "work done while holding the lock")
	fs.DurationVar(&o.Op, "timeout", 15*time.Second, "client operation timeout")
	fs.Int64Var(&o.Seed, "seed", 1, "seed for the fault plans")
	fs.StringVar(&o.Out, "out", "scry-out", "directory for histories and the report")
	fs.BoolVar(&o.Keep, "keep", false, "leave every machine, point, disk and network in place")
	fs.StringVar(&cluster.Target, "target", "etcd", "what the cluster runs: etcd, nats (JetStream, checked for confirmed messages that are lost), rqlite, openbao or vault (all three checked for lost writes and for one order of reads and writes)")
	fs.BoolVar(&cluster.PauseCut, "pause-cut", false, "pause the machines through the whole cut, until every point is ready, as Scry first did")
	fs.BoolVar(&cluster.WaitReady, "wait-ready", false, "hold traffic until every point is ready, not only until every machine has resumed from its capture")
	fs.BoolVar(&cluster.EarlyRelease, "early-release", false, "let traffic go when the capture calls return, before the points are ready, to see the cut check catch it")
	fs.BoolVar(&cluster.Unsafe, "unsafe-cut", false, "take the cut the plain way (pause, capture, resume at once), to see the cut check catch it")
	fs.IntVar(&o.Blame, "blame", 1, "broken copies whose faults are narrowed down to the guilty one")
	fs.IntVar(&o.BlameRuns, "blame-runs", 4, "copies started for each set of faults tried")
	fs.BoolVar(&o.Why, "why", false, "after naming the guilty faults, find which messages the failure takes: hold back each link around the fault, again and again")
	fs.IntVar(&o.WhyRuns, "why-runs", 0, "copies started for each link held back (default: as many as --blame-runs)")
	fs.BoolVar(&o.WhyChannels, "why-channels", true, "also hold back the stores' own traffic and client traffic between two members apart")
	fs.DurationVar(&o.WhyWindow, "why-window", time.Second, "how long before and after the fault's start each link is held back")
	fs.DurationVar(&o.Tail, "tail", 15*time.Second, "how long a narrowed-down copy runs on after its last fault")
	fs.IntVar(&o.WarmMB, "warm-mb", 0, "MiB of data written into the original before the cut, so its state takes time to reach")
	fs.StringVar(&o.ReadLevel, "read-level", "", "for rqlite: the read level its register asks for (default linearizable; weak and none are documented as possibly stale)")
	fs.BoolVar(&o.KV, "kv", false, "for nats: also run a register on JetStream's key-value store in each copy, checked for one order")
	fs.StringVar(&o.RegVia, "register-via", "", "for nats, rqlite and openbao: members the register's clients talk to, such as n2 (default: all, in turn)")
	fs.StringVar(&o.FaultMembers, "fault-members", "", "members the seeded faults land on, such as n1 (default: any)")
	fs.IntVar(&o.RegProcs, "register-processes", 3, "for nats, rqlite and openbao: client processes running the register in each copy")
	fs.IntVar(&o.Bulk, "bulk", 0, "background processes writing large values through the cut (0: none)")
	return o, version, faults
}

func runCmd(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	o, version, faults := runFlags(fs)
	fs.Parse(args)
	if cluster.Target != "etcd" {
		if *version == "v3.4.3" {
			*version = map[string]string{"nats": "v2.10.22", "rqlite": "v10.10.2", "openbao": "v2.7.4", "vault": "v2.2.3"}[cluster.Target]
		}
		if o.Extra == defaultStoreFlags {
			o.Extra = ""
		}
	}
	if cluster.Target == "rqlite" || cluster.Target == "openbao" || cluster.Target == "vault" {
		o.KV = true // its register is the main check
	}
	o.Faults = strings.Split(*faults, ",")
	if *faults == "all" {
		o.Faults = fault.Kinds
		o.allFaults = true
	}
	fit(o, runtime.NumCPU())
	return run(o, *version)
}

func run(o *options, version string) error {
	os.MkdirAll(o.Out, 0o755)
	if o.Self == "" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		o.Self = exe
	}
	if o.Store == "" {
		bin, err := fetchStore(cluster.Target, version, filepath.Join(o.Out, "store"))
		if err != nil {
			return err
		}
		o.Store = bin
	}
	if _, err := plat.Run(context.Background(), "node", "list"); err != nil {
		return fmt.Errorf("the platform's command line does not answer: %w", err)
	}
	ws, err := plat.Workers(context.Background())
	if err != nil {
		return fmt.Errorf("list workers: %w", err)
	}
	cluster.Workers = ws
	fmt.Fprintf(os.Stderr, "workers: %s\n", strings.Join(ws, ", "))
	var kept []string
	for _, k := range o.Faults {
		if !fault.Known(k) {
			return fmt.Errorf("unknown fault %q (kinds: %s, or two joined by +)", k, strings.Join(fault.Kinds, ", "))
		}
		two := false
		for _, p := range fault.Pair(k) {
			two = two || fault.NeedsTwo[p]
		}
		if two && len(ws) < 2 {
			if !o.allFaults {
				return fmt.Errorf("fault %q needs a second server; this platform has one worker", k)
			}
			continue
		}
		kept = append(kept, k)
	}
	o.Faults = kept
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	prefix := fmt.Sprintf("scry%d", time.Now().Unix()%100000)
	ledger := &cluster.Ledger{}
	rep := runReport{Started: time.Now().UTC().Format(time.RFC3339), Options: *o, Workers: ws}
	defer func() {
		if !o.Keep {
			cctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			if err := ledger.Cleanup(cctx); err != nil {
				rep.Cleanup = err.Error()
			} else {
				rep.Cleanup = "every machine, point, disk and network this run made is removed"
			}
			fmt.Println(rep.Cleanup)
		}
		writeReport(o.Out, &rep)
	}()
	fail := func(err error) error { rep.Error = err.Error(); return err }

	// The original cluster, with data and a load that runs through the cut.
	t0 := time.Now()
	origin, err := cluster.Origin(ctx, cluster.Config{Prefix: prefix, Store: o.Store, Self: o.Self, Memory: o.Memory, Extra: o.Extra}, ledger)
	if err != nil {
		return fail(err)
	}
	rep.Origin = askProbe(ctx, origin, 60*time.Second)
	rep.BootMS = time.Since(t0).Milliseconds()
	if !rep.Origin.Healthy {
		for _, n := range append([]string{"c"}, cluster.Members...) {
			for _, f := range []string{"/store.log", "/relay.log"} {
				if b, err := plat.ReadFile(ctx, origin.Machines[n].ID, f); err == nil && len(b) > 0 {
					if len(b) > 1500 {
						b = b[len(b)-1500:]
					}
					fmt.Fprintf(os.Stderr, "--- %s %s:\n%s\n", n, f, b)
				}
			}
		}
		fmt.Fprintf(os.Stderr, "probe: %+v\n", rep.Origin)
		return fail(fmt.Errorf("the original cluster did not become healthy"))
	}
	if cluster.Target == "vault" {
		// The key share stays with the client; each member gets a copy, so
		// that it unseals itself when its store starts again (every copy
		// inherits both).
		if err := shareUnsealKey(ctx, origin); err != nil {
			return fail(fmt.Errorf("unseal key: %w", err))
		}
	}
	// nats: a store checked with unique adds read back at the end (JetStream,
	// or the SQLite store), rather than etcd's own workloads.
	nats := cluster.Target != "etcd"
	add, readBack, reg := "streampub", "streamread", "kvregister"
	switch cluster.Target {
	case "rqlite":
		add, readBack, reg = "sqladd", "sqlread", "sqlregister"
	case "openbao", "vault":
		add, readBack, reg = "baoadd", "baoread", "baoregister"
	}
	if !nats {
		if _, err := origin.Client(ctx, 2*time.Minute, "/scry", "client", "seed", "--keys", "1000"); err != nil {
			return fail(fmt.Errorf("seed: %w", err))
		}
	}
	if o.WarmMB > 0 {
		t := time.Now()
		if _, err := origin.Client(ctx, time.Hour, "/scry", "client", "fill", "--mb", fmt.Sprint(o.WarmMB), "--processes", "4", "--timeout", "30s"); err != nil {
			return fail(fmt.Errorf("fill: %w", err))
		}
		rep.WarmMS = time.Since(t).Milliseconds()
		fmt.Printf("warm: %d MiB written in %dms\n", o.WarmMB, rep.WarmMS)
	}
	rep.ReachMS = time.Since(t0).Milliseconds()
	load := []string{"/scry", "client", "register", "--processes", "2",
		"--think", o.LoadThink.String(), "--duration", "4h", "--timeout", o.Op.String(), "--out", "/reg.jsonl"}
	if nats {
		// The publishes that run through the cut, checked in every copy.
		load = []string{"/scry", "client", add, "--endpoints", cluster.TargetEndpoints(), "--processes", "2", "--seed", "0",
			"--think", o.LoadThink.String(), "--duration", "4h", "--timeout", o.Op.String(), "--out", "/reg.jsonl"}
	}
	if err := origin.Background(ctx, "/reg.log", load...); err != nil {
		return fail(err)
	}
	if o.Bulk > 0 {
		if err := origin.Background(ctx, "/bulk.log", "/scry", "client", "bulk", "--processes", fmt.Sprint(o.Bulk),
			"--duration", "20s", "--timeout", o.Op.String()); err != nil {
			return fail(err)
		}
	}
	time.Sleep(3 * time.Second)
	before := askProbe(ctx, origin, 10*time.Second)
	for _, m := range before.Cluster.Members {
		if m.Revision > 0 && (rep.PreCut == 0 || m.Revision < rep.PreCut) {
			rep.PreCut = m.Revision
		}
	}

	// One cut of the whole cluster.
	cut, err := cluster.TakeCut(ctx, origin, prefix+"-cut", ledger)
	rep.Cut = cut
	if err != nil {
		return fail(err)
	}
	fmt.Printf("cut: traffic held %dms (asking the relays %dms; let go on every machine's resume: %v); machines paused %dms; points ready after %dms; origin counts: %d connections, %d bytes, consistent=%v\n",
		cut.StillMS, cut.HoldMS, cut.Signal, cut.HeldMS, cut.ReadyMS, cut.Origin.Pairs, cut.Origin.Bytes, cut.Origin.OK)
	next := 0
	var mu sync.Mutex
	number := func() int { mu.Lock(); defer mu.Unlock(); next++; return next }

	// Settle: many copies at once; each must have one leader and one data
	// hash quickly, and all must start from the same data.
	if o.Settle > 0 {
		s := &settleReport{Copies: o.Settle, WithinMS: o.Within.Milliseconds()}
		rep.Settle = s
		memBefore := memAvailable()
		var copies []*cluster.Cluster
		start := time.Now()
		cluster.Par(o.Settle, o.SettleParallel, func(int) {
			k := number()
			r := copyResult{Copy: k}
			c, took, err := cluster.Copy(ctx, cut, prefix, k, ledger)
			r.StartMS = took.Milliseconds()
			if c != nil {
				r.Cut = c.Cut
			}
			if err != nil {
				r.Probe.Error = err.Error()
			} else {
				mu.Lock()
				copies = append(copies, c)
				mu.Unlock()
				r.Probe = askProbe(ctx, c, o.Window)
				r.SettledMS = r.Probe.TookMS
				if len(r.Probe.Cluster.Members) > 0 && len(rep.Origin.Cluster.Members) > 0 {
					r.SameTerm = r.Probe.Cluster.Members[0].Term == rep.Origin.Cluster.Members[0].Term
				}
				r.Pass = r.Probe.Healthy && r.SettledMS <= o.Within.Milliseconds()
				if cluster.Target == "etcd" {
					if states, err := cluster.Relays(ctx, c, "count"); err == nil {
						co := cluster.CarryOnOf(states)
						r.Carry = &co
					}
				}
			}
			mu.Lock()
			s.Results = append(s.Results, r)
			mu.Unlock()
			carry := ""
			if co := r.Carry; co != nil {
				carry = fmt.Sprintf("; connections at the cut %d, kept %d, ended %d, new %d, bytes sent again %d", co.AtCut, co.Kept, co.Ended, co.New, co.Resent)
			}
			fmt.Printf("settle copy %2d: started in %4dms, serving in %dms, settled=%v in %dms, kept leader=%v%s\n", k, r.StartMS, r.Probe.ReadyMS, r.Probe.Healthy, r.SettledMS, r.SameTerm, carry)
		})
		s.StartedMS = time.Since(start).Milliseconds()
		s.MemoryUsed = memBefore - memAvailable()
		s.MemoryNom = int64(len(copies)*len(cluster.All)) * parseSize(o.Memory)
		sort.Slice(s.Results, func(i, j int) bool { return s.Results[i].Copy < s.Results[j].Copy })
		var settled []int64
		for _, r := range s.Results {
			if r.Probe.Healthy {
				settled = append(settled, r.SettledMS)
			}
			if r.Pass {
				s.Passed++
			}
			if r.SameTerm {
				s.KeptLeader++
			}
			if r.Cut.Machines > 0 {
				s.CutChecked++
				s.CutPairs += r.Cut.Pairs
				s.CutBytes += r.Cut.Bytes
				s.CutLost += r.Cut.InFlight
				if r.Cut.OK {
					s.CutOK++
				}
			}
		}
		var ready []int64
		for _, r := range s.Results {
			if r.Probe.ReadyMS > 0 || r.Probe.Healthy {
				ready = append(ready, r.StartMS+r.Probe.ReadyMS)
			}
			if co := r.Carry; co != nil {
				s.CarryAtCut += co.AtCut
				s.CarryKept += co.Kept
				s.CarryEnded += co.Ended
				s.CarryNew += co.New
				s.Resent += co.Resent
			}
		}
		sort.Slice(ready, func(i, j int) bool { return ready[i] < ready[j] })
		if len(ready) > 0 {
			s.ReadyP50 = ready[len(ready)/2]
		}
		sort.Slice(settled, func(i, j int) bool { return settled[i] < settled[j] })
		if len(settled) > 0 {
			s.SettledP50, s.SettledMax = settled[len(settled)/2], settled[len(settled)-1]
		}
		if rep.PreCut > 0 {
			s.Identical = checkIdentity(ctx, append([]*cluster.Cluster{origin}, copies...), rep.PreCut)
		}
		fmt.Printf("settle: %d of %d copies settled within %v (median %dms, slowest %dms); %d kept their leader; identical start: %v\n",
			s.Passed, s.Copies, o.Within, s.SettledP50, s.SettledMax, s.KeptLeader, identityWord(s.Identical))
		fmt.Printf("cut check: %d of %d copies' points consistent; %d connections, %d bytes compared, %d bytes in flight at the cut\n",
			s.CutOK, s.CutChecked, s.CutPairs, s.CutBytes, s.CutLost)
		if s.CarryAtCut > 0 {
			fmt.Printf("carry on: of %d connections between machines open at the cut, %d carried on through the fork and %d ended; %d new; %d bytes in flight at the cut sent again\n",
				s.CarryAtCut, s.CarryKept, s.CarryEnded, s.CarryNew, s.Resent)
		}
		for _, c := range copies {
			ledger.Remove(context.Background(), c)
		}
	}

	// Sweep: copies broken each their own way while workloads run.
	var runCopyFor func(plan fault.Plan, dur time.Duration) copyRun
	runCopy := func(plan fault.Plan) copyRun { return runCopyFor(plan, o.Duration) }
	runCopyFor = func(plan fault.Plan, dur time.Duration) copyRun {
		k := number()
		r := copyRun{Copy: k, Plan: plan}
		c, _, err := cluster.Copy(ctx, cut, prefix, k, ledger)
		if err != nil {
			r.Error = err.Error()
			return r
		}
		defer ledger.Remove(context.Background(), c)
		r.Settled = askProbe(ctx, c, 30*time.Second)
		work := []string{"/scry", "client", "lockset", "--processes", "6",
			"--ttl", fmt.Sprint(o.TTL), "--hold", o.Hold.String(), "--timeout", o.Op.String(),
			"--duration", dur.String(), "--out", "/lock.jsonl"}
		if nats {
			// The publisher carried over from the original is stopped first:
			// its confirmed publishes from before the cut are still checked,
			// but after the fork its connection is the original's, which the
			// copy's servers never knew (see the notes on it in the report).
			c.Client(ctx, 30*time.Second, "sh", "-c", "pkill -TERM -f 'client "+add+"'; sleep 1")
			work = []string{"/scry", "client", add, "--endpoints", cluster.TargetEndpoints(), "--processes", "4",
				"--seed", fmt.Sprint(k), "--timeout", o.Op.String(), "--duration", dur.String(), "--out", "/lock.jsonl"}
		}
		if err := c.Background(ctx, "/lock.log", work...); err != nil {
			r.Error = err.Error()
			return r
		}
		if nats && o.KV {
			kv := []string{"/scry", "client", reg, "--endpoints", via(cluster.TargetEndpoints(), o.RegVia), "--processes", fmt.Sprint(o.RegProcs),
				"--seed", fmt.Sprint(k), "--timeout", o.Op.String(), "--duration", dur.String(), "--out", "/kv.jsonl"}
			if o.ReadLevel != "" {
				kv = append(kv, "--level", o.ReadLevel)
			}
			if err := c.Background(ctx, "/kv.log", kv...); err != nil {
				r.Error = err.Error()
				return r
			}
		}
		members := map[string]string{}
		for _, n := range cluster.Members {
			members[n] = c.Machines[n].ID
		}
		members["c"] = c.Machines["c"].ID // for steps that hold back what the client sends
		fctx, cancel := context.WithTimeout(ctx, dur)
		if o.FaultMembers != "" && plan.Script == nil {
			plan.Targets = strings.Split(o.FaultMembers, ",")
		}
		r.Events = fault.Run(fctx, plan, members, cluster.Members)
		cancel()
		fault.Heal(members)
		time.Sleep(o.Op + 2*time.Second)
		r.Healed = askProbe(ctx, c, 60*time.Second)
		c.Client(ctx, 30*time.Second, "sh", "-c", "pkill -TERM -f 'client register'; pkill -TERM -f 'client streampub'; pkill -TERM -f 'client kvregister'; pkill -TERM -f 'client sql'; pkill -TERM -f 'client bao'; sleep 1")
		final := []string{"/scry", "client", "readset", "--timeout", "5s", "--out", "/final.jsonl"}
		if nats {
			final = []string{"/scry", "client", readBack, "--endpoints", cluster.TargetEndpoints(), "--timeout", "10s", "--out", "/final.jsonl"}
		}
		if _, err := c.Client(ctx, 3*time.Minute, final...); err != nil {
			r.Error = "final read: " + err.Error()
			if !nats {
				// For etcd the final read is how a confirmed add is found;
				// without it nothing can be judged. (For JetStream a stream
				// that cannot be read back is itself the finding.)
				r.Invalid = true
			}
		}
		dir := filepath.Join(o.Out, fmt.Sprintf("copy%02d", k))
		os.MkdirAll(dir, 0o755)
		var lock bytes.Buffer
		for _, f := range []string{"/lock.jsonl", "/final.jsonl", "/reg.jsonl", "/kv.jsonl"} {
			b, err := plat.ReadFile(ctx, c.Machines["c"].ID, f)
			if err != nil {
				continue
			}
			os.WriteFile(filepath.Join(dir, strings.TrimPrefix(f, "/")), b, 0o644)
			// For nats, the publishes made before the cut are part of the
			// same set: every one confirmed must still be in every copy.
			if (f != "/reg.jsonl" || nats) && f != "/kv.jsonl" {
				lock.Write(b)
			}
		}
		os.WriteFile(filepath.Join(dir, "lockset.jsonl"), lock.Bytes(), 0o644)
		// When a schedule run is on, keep each member relay's record or its
		// replay stay-in-step report. Both files are absent in a normal run.
		for _, n := range cluster.Members {
			for _, f := range []string{"/schedule.jsonl", "/schedule-in.jsonl.report"} {
				if b, err := plat.ReadFile(ctx, c.Machines[n].ID, f); err == nil && len(b) > 0 {
					os.WriteFile(filepath.Join(dir, n+strings.ReplaceAll(f, "/", ".")), b, 0o644)
				}
			}
		}
		checks := []string{"lockset.jsonl", "reg.jsonl"}
		if nats {
			checks = checks[:1]
			if o.KV {
				checks = append(checks, "kv.jsonl")
			}
		}
		for _, h := range checks {
			v, err := checkHistory(filepath.Join(dir, h), 2*time.Minute)
			if err != nil {
				r.Error += " check " + h + ": " + err.Error()
				continue
			}
			r.Verdicts = append(r.Verdicts, v)
			if nats && v.LockSet != nil && !v.LockSet.FinalRead {
				r.Broken = true // the stream itself could not be read back: lost whole
				r.Error += " the stream could not be read back"
			}
			if (v.LockSet != nil && v.LockSet.Lost > 0) || (v.Register != nil && v.Register.Ordered == "no") {
				r.Broken = true
			}
		}
		odd := r.Broken
		for _, v := range r.Verdicts {
			odd = odd || (v.Register != nil && v.Register.Ordered != "yes")
		}
		if odd {
			// Keep what each member logged, to read what it believed.
			for _, n := range cluster.Members {
				if b, err := plat.ReadFile(ctx, c.Machines[n].ID, "/store.log"); err == nil {
					if len(b) > 4<<20 {
						b = b[len(b)-4<<20:]
					}
					os.WriteFile(filepath.Join(dir, n+".store.log"), b, 0o644)
				}
			}
		}
		fmt.Printf("sweep copy %2d %-9s %s\n", k, plan.Kind, summary(r))
		return r
	}
	cluster.Par(o.Sweep, o.SweepParallel, func(i int) {
		r := runCopy(fault.Plan{Kind: o.Faults[i%len(o.Faults)], Every: o.Every, For: o.For, Seed: o.Seed + int64(i)})
		mu.Lock()
		rep.Copies = append(rep.Copies, r)
		mu.Unlock()
	})
	sort.Slice(rep.Copies, func(i, j int) bool { return rep.Copies[i].Copy < rep.Copies[j].Copy })

	// Replay: each failing copy again, from the same cut, with the same plan.
	if o.Replay > 0 {
		for _, f := range rep.Copies {
			if !f.Broken {
				continue
			}
			rp := replayResult{Of: f.Copy, Plan: f.Plan, Runs: o.Replay}
			cluster.Par(o.Replay, o.SweepParallel, func(int) {
				r := runCopy(f.Plan)
				mu.Lock()
				rp.Copies = append(rp.Copies, r.Copy)
				if r.Broken {
					rp.Again++
				}
				mu.Unlock()
			})
			sort.Ints(rp.Copies)
			rep.Replays = append(rep.Replays, rp)
			fmt.Printf("replay of copy %d (%s): failed again in %d of %d\n", f.Copy, f.Plan.Kind, rp.Again, rp.Runs)
		}
	}

	// Blame: for the first broken copies, which of their faults did it,
	// and when it has to land.
	blamed, whyDone := 0, false
	for _, f := range rep.Copies {
		if !f.Broken || blamed >= o.Blame {
			continue
		}
		blamed++
		try := func(script []fault.Step, runs int) (int, int) {
			broke, judged := 0, 0
			cluster.Par(runs, o.SweepParallel, func(int) {
				plan := fault.Plan{Kind: f.Plan.Kind, Script: script}
				if len(script) == 0 {
					plan = fault.Plan{Kind: fault.None} // a control: the same time, no fault
				}
				r := runCopyFor(plan, scriptDuration(script, o.Tail))
				mu.Lock()
				if !r.Invalid {
					judged++
					if r.Broken {
						broke++
					}
				}
				mu.Unlock()
			})
			return broke, judged
		}
		b := blame(f, o.BlameRuns, try)
		fmt.Printf("blame of copy %d: guilty: %s\n", f.Copy, describe(b.Guilty))
		// The why step works on the guilty faults, or, when no smaller set
		// held up (a failure that needs several faults at once), on all the
		// copy's faults, which did break it clearly more often.
		faults := b.Guilty
		if len(faults) == 0 && b.AllBreak {
			faults = b.Faults
			fmt.Printf("blame of copy %d: no smaller set held up, so the why step takes all its faults\n", f.Copy)
		}
		if o.Why && len(faults) > 0 && !whyDone {
			wr := o.WhyRuns
			if wr == 0 {
				wr = o.BlameRuns
			}
			b.Why = why(f.Copy, faults, wr, o.WhyWindow, o.WhyChannels, try)
			// The why step runs once, on the first copy whose guilty faults
			// break it often enough for a link to show.
			whyDone = !b.Why.TooRare
		}
		rep.Blames = append(rep.Blames, b)
	}
	return nil
}

func parseSize(s string) int64 {
	var n int64
	var unit string
	fmt.Sscanf(s, "%d%s", &n, &unit)
	switch strings.ToUpper(strings.TrimSuffix(strings.TrimSuffix(unit, "iB"), "B")) {
	case "K":
		return n << 10
	case "M":
		return n << 20
	case "G":
		return n << 30
	}
	return n
}

// writeReport saves the report as JSON and as a short Markdown summary.
func writeReport(dir string, r *runReport) {
	b, _ := json.MarshalIndent(r, "", "  ")
	os.WriteFile(filepath.Join(dir, "report.json"), b, 0o644)
	var m strings.Builder
	fmt.Fprintf(&m, "# Scry run %s\n\n", r.Started)
	if len(r.Workers) > 1 {
		fmt.Fprintf(&m, "- Servers: %s. Members of the original were spread over them, and every member of a copy started on another server than its original.\n", strings.Join(r.Workers, ", "))
	}
	if r.Cut != nil {
		fmt.Fprintf(&m, "- Cut: traffic between machines was held for %d ms; the machines were paused for %d ms; the points were ready %d ms after the first pause.\n", r.Cut.StillMS, r.Cut.HeldMS, r.Cut.ReadyMS)
	}
	if s := r.Settle; s != nil {
		fmt.Fprintf(&m, "- Settle: %d of %d copies had one leader and one data hash within %d ms (median %d ms, slowest %d ms). %d kept the original's leader. All copies were started in %d ms.\n",
			s.Passed, s.Copies, s.WithinMS, s.SettledP50, s.SettledMax, s.KeptLeader, s.StartedMS)
		if s.Identical != nil {
			fmt.Fprintf(&m, "- Identical start: %d members of the original and every copy hashed their data at revision %d; %d with another hash, %d with no answer.\n", s.Identical.Members, s.Identical.Revision, s.Identical.Differ, s.Identical.Silent)
		}
		if s.CutChecked > 0 {
			fmt.Fprintf(&m, "- Cut check: in %d of %d copies, no machine's point had received a byte that the other end's point had not sent (%d connections, %d bytes compared; %d bytes were in flight and are lost at the cut).\n", s.CutOK, s.CutChecked, s.CutPairs, s.CutBytes, s.CutLost)
		}
		if s.MemoryNom > 0 {
			fmt.Fprintf(&m, "- Memory: the copies' machines were given %.1f GiB; the host's available memory fell by %.1f GiB while they ran.\n",
				float64(s.MemoryNom)/(1<<30), float64(s.MemoryUsed)/(1<<30))
		}
	}
	if len(r.Copies) > 0 {
		fmt.Fprintf(&m, "\n| copy | fault | faults done | lock adds confirmed | lost | register ops | one order | broken |\n|---|---|---|---|---|---|---|---|\n")
		for _, c := range r.Copies {
			var conf, lost, ops int
			order := "-"
			for _, v := range c.Verdicts {
				if v.LockSet != nil {
					conf, lost = v.LockSet.Confirmed, v.LockSet.Lost
				}
				if v.Register != nil {
					ops, order = v.Register.Ops, v.Register.Ordered
				}
			}
			fmt.Fprintf(&m, "| %d | %s | %d | %d | %d | %d | %s | %v |\n", c.Copy, c.Plan.Kind, len(c.Events), conf, lost, ops, order, c.Broken)
		}
	}
	for _, rp := range r.Replays {
		fmt.Fprintf(&m, "\n- Replay of copy %d (%s, seed %d): failed again in %d of %d runs (copies %v).", rp.Of, rp.Plan.Kind, rp.Plan.Seed, rp.Again, rp.Runs, rp.Copies)
	}
	if s := r.Settle; s != nil && s.CarryAtCut > 0 {
		fmt.Fprintf(&m, "- Connections through the fork: of %d connections between machines open at the cut (over every copy), %d carried on unbroken and %d ended; %d were opened anew. %d bytes that were in flight at the cut were sent again, so none was lost.\n",
			s.CarryAtCut, s.CarryKept, s.CarryEnded, s.CarryNew, s.Resent)
	}
	if s := r.Settle; s != nil && s.ReadyP50 > 0 && r.ReachMS > 0 {
		fmt.Fprintf(&m, "- Fork or boot, until the cluster serves at the cut's state: %.1f s by booting a cluster (%.1f s) and writing %d MiB into it, %.1f s by starting a copy (median): %.1f times faster.\n",
			float64(r.ReachMS)/1000, float64(r.BootMS)/1000, r.Options.WarmMB, float64(s.ReadyP50)/1000, float64(r.ReachMS)/float64(max(s.ReadyP50, 1)))
	}
	if s := r.Settle; s != nil && len(s.Results) > 0 && r.ReachMS > 0 {
		var t []int64
		for _, c := range s.Results {
			t = append(t, c.StartMS+c.SettledMS)
		}
		sort.Slice(t, func(i, j int) bool { return t[i] < t[j] })
		fork := t[len(t)/2]
		fmt.Fprintf(&m, "- Fork or boot, until every member's data is checked equal: %.1f s by booting and filling a cluster (%.1f s of it writing %d MiB), %.1f s by starting a copy (median): %.1f times faster.\n",
			float64(r.ReachMS)/1000, float64(r.WarmMS)/1000, r.Options.WarmMB, float64(fork)/1000, float64(r.ReachMS)/float64(max(fork, 1)))
	}
	leader := ""
	for _, mb := range r.Origin.Cluster.Members {
		if mb.ID != 0 && mb.ID == r.Origin.Cluster.Leader {
			leader = strings.TrimPrefix(strings.Split(mb.Endpoint, ":")[1], "//")
		}
	}
	for _, b := range r.Blames {
		fmt.Fprintf(&m, "\n\n## Which fault broke copy %d\n\n", b.Of)
		if leader != "" {
			fmt.Fprintf(&m, "The leader at the cut, which copies keep, was %s.\n\n", leader)
		}
		if b.Control != nil {
			fmt.Fprintf(&m, "A set of faults counts as breaking it only when it breaks clearly more copies than no fault does (one-sided Fisher test against the no-fault copies, p < 0.05). A set whose count is neither clearly above nor clearly at the no-fault rate gets more copies, up to three times as many. The smallest set found is then tried on fresh copies and named only if they alone say so.\n\n")
		}
		for _, t := range b.Tests {
			fmt.Fprintf(&m, "    %s\n", t)
		}
		if c := b.Confirm; c != nil {
			fmt.Fprintf(&m, "    %s\n", c)
		}
		if len(b.Guilty) > 0 {
			fmt.Fprintf(&m, "\nGuilty: %s (%d copies run to find it).\n", describe(b.Guilty), b.Copies)
		} else if len(b.Unconfirmed) > 0 {
			fmt.Fprintf(&m, "\n%s looked guilty but did not hold up on fresh copies, so no fault is named (%d copies run).\n", describe(b.Unconfirmed), b.Copies)
		} else {
			fmt.Fprintf(&m, "\nNo set of its faults breaks it clearly more often than no fault (%d copies run).\n", b.Copies)
		}
		if w := b.Why; w != nil {
			fmt.Fprintf(&m, "\nWhich messages it takes: the faults again, %d copies a try, each time with what one machine sends to one other held back from %.1f s before the fault to %.1f s after it starts, then let go:\n\n",
				w.Base.Runs, float64(w.Window)/1000, float64(w.Window)/1000)
			fmt.Fprintf(&m, "    %s %s\n", bar(w.Base.Broken, w.Base.Runs), w.Base)
			if w.TooRare {
				fmt.Fprintf(&m, "\nThe faults alone broke it in under a quarter of the copies, too rarely for holding back a link to show anything, so no link was tried.\n")
			}
			for _, l := range w.Links {
				mark := ""
				if l.Holds {
					mark = fmt.Sprintf("   <- without it, less often (on fresh copies: %d of %d, against %d of %d with nothing held back)", l.Again.Broken, l.Again.Runs, l.BaseAgain.Broken, l.BaseAgain.Runs)
				} else if l.Less {
					mark = "   (looked rarer, but not on a second look)"
				} else if l.More {
					mark = "   <- held back, more often"
				}
				fmt.Fprintf(&m, "    %s %s%s\n", bar(l.Test.Broken, l.Test.Runs), l.Test, mark)
			}
			switch {
			case w.TooRare:
			case len(w.Takes) > 0:
				fmt.Fprintf(&m, "\nIt takes what went from %s (%d copies run).\n", strings.Join(w.Takes, "; "), w.Copies)
			default:
				fmt.Fprintf(&m, "\nHolding back no one link made it clearly rarer (%d copies run).\n", w.Copies)
			}
		}
		if len(b.Members) > 0 {
			fmt.Fprintf(&m, "\nOn the other members:\n\n")
			for _, t := range b.Members {
				fmt.Fprintf(&m, "    %s\n", t)
			}
		}
		if w := b.Window; w != nil {
			fmt.Fprintf(&m, "\nMoved earlier and later:\n\n")
			for _, t := range w.Tried {
				fmt.Fprintf(&m, "    %s\n", t)
			}
			if w.Found {
				fmt.Fprintf(&m, "\nIt broke when it started between %.1f s and %.1f s.\n", float64(w.From)/1000, float64(w.To)/1000)
			}
		}
		if sh := b.Shorter; sh != nil {
			fmt.Fprintf(&m, "\nShorter:\n\n")
			for _, t := range sh.Tried {
				fmt.Fprintf(&m, "    %s\n", t)
			}
		}
	}
	if r.Error != "" {
		fmt.Fprintf(&m, "\n\nError: %s\n", r.Error)
	}
	fmt.Fprintf(&m, "\n\nCleanup: %s\n", r.Cleanup)
	os.WriteFile(filepath.Join(dir, "report.md"), []byte(m.String()), 0o644)
	fmt.Print("\n" + m.String())
}

// fit sizes the run to the host when sizes were left at -1, so the same
// command runs on a 2-CPU server and on a 4-CPU one without starving the
// machines of CPU (a starved control copy would look like a lost update).
func fit(o *options, cpus int) {
	pick := func(v *int, per, max int) {
		if *v < 0 {
			*v = per * cpus
			if *v > max {
				*v = max
			}
			if *v < 1 {
				*v = 1
			}
		}
	}
	pick(&o.Settle, 5, 20)
	pick(&o.SettleParallel, 1, 4)
	pick(&o.Sweep, 2, 8)
	if o.SweepParallel < 1 {
		o.SweepParallel = o.Sweep
	}
	fmt.Printf("host: %d CPUs; settle %d copies (%d at once), sweep %d copies\n", cpus, o.Settle, o.SettleParallel, o.Sweep)
}

func identityWord(id *identity) string {
	switch {
	case id == nil:
		return "not checked"
	case id.Agree:
		return "true"
	case id.Differ > 0:
		return fmt.Sprintf("false (%d members differ)", id.Differ)
	default:
		return fmt.Sprintf("no different hash, %d answers missing", id.Silent)
	}
}

// via keeps those of a comma-separated list of endpoints that name one of
// the given members (all of them when members is empty).
func via(endpoints, members string) string {
	if members == "" {
		return endpoints
	}
	var keep []string
	for _, e := range strings.Split(endpoints, ",") {
		for _, m := range strings.Split(members, ",") {
			if strings.Contains(e, "//"+m+":") || strings.HasPrefix(e, m+":") {
				keep = append(keep, e)
			}
		}
	}
	return strings.Join(keep, ",")
}

func shareUnsealKey(ctx context.Context, c *cluster.Cluster) error {
	key, err := plat.ReadFile(ctx, c.Machines["c"].ID, "/bao.unseal")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp("", "unseal")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	f.Write(key)
	f.Close()
	for _, n := range cluster.Members {
		if err := plat.WriteFile(ctx, c.Machines[n].ID, "/unseal.key", f.Name(), "0600"); err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
	}
	return nil
}
