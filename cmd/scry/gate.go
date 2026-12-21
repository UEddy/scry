package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/UEddy/scry/internal/cluster"
	"github.com/UEddy/scry/internal/plat"
	"github.com/UEddy/scry/internal/probe"
)

type probeAnswer struct {
	Healthy bool          `json:"healthy"`
	TookMS  int64         `json:"took_ms"`
	Cluster probe.Cluster `json:"cluster"`
	Error   string        `json:"error,omitempty"`
}

type copyResult struct {
	Copy      int         `json:"copy"`
	StartMS   int64       `json:"start_ms"` // making the network and all four machines
	SettledMS int64       `json:"settled_ms"`
	Probe     probeAnswer `json:"probe"`
	Logs      []string    `json:"logs,omitempty"`
	Pass      bool        `json:"pass"`
	SameTerm  bool        `json:"same_term"` // the leader from before the cut kept leading: no election was needed
}

type gateReport struct {
	Copies      int          `json:"copies"`
	Healthy     int          `json:"healthy_within"`
	WithinMS    int64        `json:"within_ms"`
	Origin      probeAnswer  `json:"origin"`
	Cut         *cluster.Cut `json:"cut"`
	Results     []copyResult `json:"results"`
	SettledP50  int64        `json:"settled_p50_ms"`
	SettledMax  int64        `json:"settled_max_ms"`
	AllCopiesMS int64        `json:"all_copies_started_ms"`
	Identical   *identity    `json:"identical,omitempty"`
	Error       string       `json:"error,omitempty"`
}

// identity is the check that every copy started from the same data: every
// member of every copy, and of the original, has one hash at one revision
// that all of them had reached.
type identity struct {
	Revision int64    `json:"revision"`
	Hash     uint32   `json:"hash"`
	Members  int      `json:"members_checked"`
	Agree    bool     `json:"agree"`
	Odd      []string `json:"odd,omitempty"`
}

func checkIdentity(ctx context.Context, clusters []*cluster.Cluster, rev int64) *identity {
	id := &identity{Revision: rev, Agree: true}
	first := true
	for _, c := range clusters {
		out, err := c.Client(ctx, 30*time.Second, "/scry", "probe", "--hash-at", fmt.Sprint(rev))
		if err != nil {
			id.Agree = false
			id.Odd = append(id.Odd, c.Name+": "+err.Error())
			continue
		}
		var ms []probe.Member
		if err := json.Unmarshal(out, &ms); err != nil {
			id.Agree = false
			id.Odd = append(id.Odd, c.Name+": "+err.Error())
			continue
		}
		for _, m := range ms {
			if m.Error != "" {
				id.Agree = false
				id.Odd = append(id.Odd, fmt.Sprintf("%s %s: %s", c.Name, m.Endpoint, m.Error))
				continue
			}
			id.Members++
			if first {
				id.Hash, first = m.Hash, false
			} else if m.Hash != id.Hash {
				id.Agree = false
				id.Odd = append(id.Odd, fmt.Sprintf("%s %s: hash %d", c.Name, m.Endpoint, m.Hash))
			}
		}
	}
	return id
}

func askProbe(ctx context.Context, c *cluster.Cluster, within time.Duration) probeAnswer {
	out, err := c.Client(ctx, within+20*time.Second, "/scry", "probe", "--within", within.String())
	var a probeAnswer
	if err != nil {
		a.Error = err.Error()
		return a
	}
	if err := json.Unmarshal(out, &a); err != nil {
		a.Error = fmt.Sprintf("bad answer %q: %v", out, err)
	}
	return a
}

// gateCmd: build a loaded cluster, cut it, start N copies and check each
// settles with one leader and one data hash within the time allowed.
func gateCmd(args []string) error {
	fs := flag.NewFlagSet("gate", flag.ExitOnError)
	store := fs.String("store", "", "the store's server binary")
	self := fs.String("self", "", "the scry binary for the client machine; this one, unless given")
	copies := fs.Int("copies", 20, "how many copies")
	parallel := fs.Int("parallel", 4, "copies started at once")
	within := fs.Duration("within", 5*time.Second, "time each copy has to settle to pass")
	window := fs.Duration("window", 30*time.Second, "how long to keep watching a copy that has not settled")
	loadThink := fs.Duration("load-think", 200*time.Millisecond, "pause between each load process's operations")
	extra := fs.String("store-flags", "", "more flags for the store's server")
	memory := fs.String("memory", "512M", "memory per machine")
	out := fs.String("out", "gate.json", "report file")
	keep := fs.Bool("keep", false, "leave everything in place at the end")
	kick := fs.Bool("kick", false, "reset connections to the original's addresses in each copy")
	fs.Parse(args)
	if *self == "" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		*self = exe
	}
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
	rep := gateReport{Copies: *copies, WithinMS: within.Milliseconds()}
	save := func() {
		b, _ := json.MarshalIndent(rep, "", "  ")
		os.WriteFile(*out, b, 0o644)
	}
	defer save()
	fail := func(err error) error { rep.Error = err.Error(); return err }

	t0 := time.Now()
	origin, err := cluster.Origin(ctx, cluster.Config{Prefix: prefix, Store: *store, Self: *self, Memory: *memory, Extra: *extra}, ledger)
	if err != nil {
		return fail(err)
	}
	fmt.Printf("origin machines up in %v\n", time.Since(t0).Round(time.Millisecond))
	rep.Origin = askProbe(ctx, origin, 60*time.Second)
	if !rep.Origin.Healthy {
		logs, _ := origin.Client(ctx, 10*time.Second, "cat", "/etc/hosts")
		return fail(fmt.Errorf("origin not healthy: %+v %s", rep.Origin, logs))
	}
	fmt.Printf("origin healthy in %dms\n", rep.Origin.TookMS)
	if _, err := origin.Client(ctx, 2*time.Minute, "/scry", "client", "seed", "--keys", "1000"); err != nil {
		return fail(fmt.Errorf("seed: %w", err))
	}
	// Load that keeps running through the cut and in every copy.
	if err := origin.Background(ctx, "/load.log", "/scry", "client", "register",
		"--processes", "2", "--think", loadThink.String(), "--duration", "2h", "--out", "/load.jsonl"); err != nil {
		return fail(err)
	}
	time.Sleep(3 * time.Second)

	// The origin's revision just before the cut: every copy must hold
	// exactly the same data up to it.
	before := askProbe(ctx, origin, 10*time.Second)
	var preCut int64
	for _, m := range before.Cluster.Members {
		if m.Revision > 0 && (preCut == 0 || m.Revision < preCut) {
			preCut = m.Revision
		}
	}
	cut, err := cluster.TakeCut(ctx, origin, prefix+"-cut", ledger)
	rep.Cut = cut
	if err != nil {
		return fail(err)
	}
	fmt.Printf("cut: paused in %dms, captured in %dms, resumed in %dms, held %dms, points ready after %dms\n", cut.PauseMS, cut.CaptureMS, cut.ResumeMS, cut.HeldMS, cut.ReadyMS)

	var mu sync.Mutex
	clusters := []*cluster.Cluster{origin}
	allStart := time.Now()
	cluster.Par(*copies, *parallel, func(i int) {
		r := copyResult{Copy: i + 1}
		c, took, err := cluster.Copy(ctx, cut, prefix, i+1, *kick, ledger)
		r.StartMS = took.Milliseconds()
		if err != nil {
			r.Probe.Error = err.Error()
		} else {
			mu.Lock()
			clusters = append(clusters, c)
			mu.Unlock()
			r.Probe = askProbe(ctx, c, *window)
			r.SettledMS = r.Probe.TookMS
			if len(r.Probe.Cluster.Members) > 0 && len(rep.Origin.Cluster.Members) > 0 {
				r.SameTerm = r.Probe.Cluster.Members[0].Term == rep.Origin.Cluster.Members[0].Term
			}
			if !r.Probe.Healthy || r.SettledMS > within.Milliseconds() {
				for _, n := range cluster.Members {
					out, _ := plat.Exec(ctx, c.Machines[n].ID, "tail", "-n", "6", "/store.log")
					r.Logs = append(r.Logs, n+": "+string(out))
				}
				var addrs []string
				for _, n := range cluster.All {
					m, _ := plat.Get(ctx, c.Machines[n].ID)
					addrs = append(addrs, n+"="+m.Address("eth0"))
				}
				r.Logs = append(r.Logs, "addresses: "+strings.Join(addrs, " "))
				out, _ := plat.Exec(ctx, c.Machines["n1"].ID, "sh", "-c", "for h in n1 n2 n3 c; do nslookup $h 2>&1 | grep -A1 Name; done; cat /etc/hosts; tail -3 /relay.log; netstat -tn | grep -c ESTABLISHED; wget -q -T 2 -O- http://n2:2382/version; echo; wget -q -T 2 -O- http://real-n2:2392/version; echo; ping -c1 -W1 n2 | head -2")
				r.Logs = append(r.Logs, "from n1: "+string(out))
			}
		}
		mu.Lock()
		rep.Results = append(rep.Results, r)
		mu.Unlock()
		fmt.Printf("copy %2d: started in %4dms, healthy=%v in %dms, same leader=%v %s\n", r.Copy, r.StartMS, r.Probe.Healthy, r.SettledMS, r.SameTerm, r.Probe.Error)
	})
	rep.AllCopiesMS = time.Since(allStart).Milliseconds()
	sort.Slice(rep.Results, func(i, j int) bool { return rep.Results[i].Copy < rep.Results[j].Copy })
	var settled []int64
	for i, r := range rep.Results {
		if r.Probe.Healthy {
			settled = append(settled, r.SettledMS)
			if r.SettledMS <= within.Milliseconds() {
				rep.Results[i].Pass = true
				rep.Healthy++
			}
		}
	}
	sort.Slice(settled, func(i, j int) bool { return settled[i] < settled[j] })
	if len(settled) > 0 {
		rep.SettledP50, rep.SettledMax = settled[len(settled)/2], settled[len(settled)-1]
	}
	if preCut > 0 {
		rep.Identical = checkIdentity(ctx, clusters, preCut)
		fmt.Printf("identical start: %d members of %d clusters, hash at revision %d agree=%v\n", rep.Identical.Members, len(clusters), preCut, rep.Identical.Agree)
	}
	fmt.Printf("GATE: %d of %d copies settled within %v; %d settled at all within %v (p50 %dms, max %dms); all copies started in %dms\n",
		rep.Healthy, rep.Copies, *within, len(settled), *window, rep.SettledP50, rep.SettledMax, rep.AllCopiesMS)
	if rep.Healthy < rep.Copies {
		return fmt.Errorf("gate not passed")
	}
	return nil
}
