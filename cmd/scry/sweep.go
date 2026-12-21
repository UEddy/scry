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
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/UEddy/scry/internal/cluster"
	"github.com/UEddy/scry/internal/fault"
	"github.com/UEddy/scry/internal/plat"
)

type copyRun struct {
	Copy     int           `json:"copy"`
	Plan     fault.Plan    `json:"plan"`
	Events   []fault.Event `json:"events"`
	Settled  probeAnswer   `json:"settled"`
	Healed   probeAnswer   `json:"healed"`
	Verdicts []verdict     `json:"verdicts"`
	Broken   bool          `json:"broken"` // a checker found lost or reordered data
	Error    string        `json:"error,omitempty"`
}

type replayResult struct {
	Of     int        `json:"of"`
	Plan   fault.Plan `json:"plan"`
	Runs   int        `json:"runs"`
	Again  int        `json:"failed_again"`
	Copies []int      `json:"copies"`
}

type sweepReport struct {
	Store   string         `json:"store"`
	Origin  probeAnswer    `json:"origin"`
	Cut     *cluster.Cut   `json:"cut"`
	Copies  []copyRun      `json:"copies"`
	Replays []replayResult `json:"replays,omitempty"`
	Error   string         `json:"error,omitempty"`
}

// sweepCmd cuts a loaded cluster, starts copies, breaks each copy its own
// way while workloads run, and checks every copy's histories.
func sweepCmd(args []string) error {
	fs := flag.NewFlagSet("sweep", flag.ExitOnError)
	store := fs.String("store", "", "the store's server binary")
	self := fs.String("self", "", "the scry binary for the machines; this one, unless given")
	copies := fs.Int("copies", 8, "how many copies")
	kinds := fs.String("faults", strings.Join(fault.Kinds, ","), "fault kinds, given to copies in turn")
	duration := fs.Duration("duration", 60*time.Second, "how long each copy runs its workload under faults")
	every := fs.Duration("every", 7*time.Second, "time between faults")
	length := fs.Duration("for", 5*time.Second, "how long each fault lasts")
	extra := fs.String("store-flags", "", "more flags for the store's server")
	memory := fs.String("memory", "256M", "memory per machine")
	ttl := fs.Int("ttl", 2, "lock lease TTL in seconds")
	hold := fs.Duration("hold", 200*time.Millisecond, "lock workload: work while holding the lock")
	timeout := fs.Duration("timeout", 10*time.Second, "client operation timeout")
	seed := fs.Int64("seed", 1, "seed for the fault plans")
	outDir := fs.String("out", "sweep", "directory for histories and the report")
	keep := fs.Bool("keep", false, "leave everything in place at the end")
	parallel := fs.Int("parallel", 8, "copies running at once")
	replay := fs.Int("replay", 0, "start each failing copy again this many times from the same cut")
	fs.Parse(args)
	if *self == "" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		*self = exe
	}
	os.MkdirAll(*outDir, 0o755)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	prefix := fmt.Sprintf("scry%d", time.Now().Unix()%100000)
	ledger := &cluster.Ledger{}
	defer func() {
		if *keep {
			return
		}
		cctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if err := ledger.Cleanup(cctx); err != nil {
			fmt.Fprintln(os.Stderr, err)
		} else {
			fmt.Printf("removed %d machines, %d points, %d networks\n", len(ledger.Machines), len(ledger.Points), len(ledger.Networks))
		}
	}()
	rep := sweepReport{Store: filepath.Base(*store)}
	save := func() {
		b, _ := json.MarshalIndent(rep, "", "  ")
		os.WriteFile(filepath.Join(*outDir, "report.json"), b, 0o644)
	}
	defer save()
	fail := func(err error) error { rep.Error = err.Error(); return err }

	origin, err := cluster.Origin(ctx, cluster.Config{Prefix: prefix, Store: *store, Self: *self, Memory: *memory, Extra: *extra}, ledger)
	if err != nil {
		return fail(err)
	}
	rep.Origin = askProbe(ctx, origin, 60*time.Second)
	if !rep.Origin.Healthy {
		return fail(fmt.Errorf("origin not healthy: %+v", rep.Origin))
	}
	if _, err := origin.Client(ctx, 2*time.Minute, "/scry", "client", "seed", "--keys", "1000"); err != nil {
		return fail(fmt.Errorf("seed: %w", err))
	}
	// The register workload starts before the cut and carries on in every copy.
	if err := origin.Background(ctx, "/reg.log", "/scry", "client", "register",
		"--processes", "3", "--think", "10ms", "--duration", "2h", "--timeout", timeout.String(), "--out", "/reg.jsonl"); err != nil {
		return fail(err)
	}
	time.Sleep(3 * time.Second)
	cut, err := cluster.TakeCut(ctx, origin, prefix+"-cut", ledger)
	rep.Cut = cut
	if err != nil {
		return fail(err)
	}
	fmt.Printf("cut held the cluster %dms; points ready after %dms\n", cut.HeldMS, cut.ReadyMS)

	kindList := strings.Split(*kinds, ",")
	var mu sync.Mutex
	var next int32
	runCopy := func(plan fault.Plan) copyRun {
		mu.Lock()
		next++
		k := int(next)
		mu.Unlock()
		r := copyRun{Copy: k, Plan: plan}
		c, _, err := cluster.Copy(ctx, cut, prefix, k, false, ledger)
		if err != nil {
			r.Error = err.Error()
			return r
		}
		defer func() {
			// A finished copy is hibernated: it keeps its state for a look
			// later and leaves the processors to the copies still running.
			for _, n := range cluster.All {
				plat.Do(context.Background(), "hibernate", c.Machines[n].ID)
			}
		}()
		r.Settled = askProbe(ctx, c, 30*time.Second)
		if err := c.Background(ctx, "/lock.log", "/scry", "client", "lockset",
			"--processes", "6", "--ttl", fmt.Sprint(*ttl), "--hold", hold.String(),
			"--timeout", timeout.String(), "--duration", duration.String(), "--out", "/lock.jsonl"); err != nil {
			r.Error = err.Error()
			return r
		}
		members := map[string]string{}
		for _, n := range cluster.Members {
			members[n] = c.Machines[n].ID
		}
		fctx, cancel := context.WithTimeout(ctx, *duration)
		r.Events = fault.Run(fctx, r.Plan, members, cluster.Members)
		cancel()
		fault.Heal(members)
		time.Sleep(*timeout + 2*time.Second) // let the last operations end
		r.Healed = askProbe(ctx, c, 60*time.Second)
		c.Client(ctx, 30*time.Second, "sh", "-c", "pkill -TERM -f 'client register'; sleep 1")
		if _, err := c.Client(ctx, 2*time.Minute, "/scry", "client", "readset", "--timeout", "5s", "--out", "/final.jsonl"); err != nil {
			r.Error = "final read: " + err.Error()
		}
		dir := filepath.Join(*outDir, fmt.Sprintf("copy%02d", r.Copy))
		os.MkdirAll(dir, 0o755)
		var lock bytes.Buffer
		for _, f := range []string{"/lock.jsonl", "/final.jsonl", "/reg.jsonl", "/lock.log", "/reg.log"} {
			b, err := plat.ReadFile(ctx, c.Machines["c"].ID, f)
			if err != nil {
				continue
			}
			os.WriteFile(filepath.Join(dir, strings.TrimPrefix(f, "/")), b, 0o644)
			if f == "/lock.jsonl" || f == "/final.jsonl" {
				lock.Write(b)
			}
		}
		os.WriteFile(filepath.Join(dir, "lockset.jsonl"), lock.Bytes(), 0o644)
		for _, h := range []string{"lockset.jsonl", "reg.jsonl"} {
			v, err := checkHistory(filepath.Join(dir, h), 2*time.Minute)
			if err != nil {
				r.Error += " check " + h + ": " + err.Error()
				continue
			}
			r.Verdicts = append(r.Verdicts, v)
			if v.LockSet != nil && v.LockSet.Lost > 0 {
				r.Broken = true
			}
			if v.Register != nil && v.Register.Ordered == "no" {
				r.Broken = true
			}
		}
		fmt.Printf("copy %2d %-9s %s\n", r.Copy, r.Plan.Kind, summary(r))
		return r
	}
	cluster.Par(*copies, *parallel, func(i int) {
		r := runCopy(fault.Plan{Kind: kindList[i%len(kindList)], Every: *every, For: *length, Seed: *seed + int64(i)})
		mu.Lock()
		rep.Copies = append(rep.Copies, r)
		mu.Unlock()
	})
	// Replay: start each failing copy again from the same cut with the same
	// fault plan, and count how often the failure comes back.
	if *replay > 0 {
		var failing []copyRun
		for _, r := range rep.Copies {
			if r.Broken {
				failing = append(failing, r)
			}
		}
		for _, f := range failing {
			rp := replayResult{Of: f.Copy, Plan: f.Plan, Runs: *replay}
			cluster.Par(*replay, *parallel, func(int) {
				r := runCopy(f.Plan)
				mu.Lock()
				rp.Copies = append(rp.Copies, r.Copy)
				if r.Broken {
					rp.Again++
				}
				mu.Unlock()
			})
			rep.Replays = append(rep.Replays, rp)
			fmt.Printf("REPLAY of copy %d (%s): failed again in %d of %d runs\n", f.Copy, f.Plan.Kind, rp.Again, rp.Runs)
		}
	}
	sort.Slice(rep.Copies, func(i, j int) bool { return rep.Copies[i].Copy < rep.Copies[j].Copy })
	fmt.Println()
	broken := 0
	for _, r := range rep.Copies {
		fmt.Printf("copy %2d %-9s %s\n", r.Copy, r.Plan.Kind, summary(r))
		if r.Broken {
			broken++
		}
	}
	fmt.Printf("SWEEP: %d of %d copies lost or reordered data\n", broken, len(rep.Copies))
	return nil
}

func summary(r copyRun) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("%d faults", len(r.Events)))
	for _, v := range r.Verdicts {
		if v.LockSet != nil {
			parts = append(parts, "lock: "+v.LockSet.Summary())
		}
		if v.Register != nil {
			parts = append(parts, fmt.Sprintf("register: %d ops, one order: %s", v.Register.Ops, v.Register.Ordered))
		}
	}
	if r.Error != "" {
		parts = append(parts, "error: "+r.Error)
	}
	return strings.Join(parts, "; ")
}
