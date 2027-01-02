// Package cluster builds a 3-node store cluster and a client on the platform,
// takes a consistent cut of all its machines, and starts whole copies of it
// from that cut, each on a network of its own.
package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/plat"
)

// Names of the machines, as they find each other on their network.
var (
	Members = []string{"n1", "n2", "n3"}
	All     = []string{"n1", "n2", "n3", "c"}
)

const image = "docker.io/library/busybox:1.37"

// waitResumesWatch follows every machine's resume-count over one long-lived
// relay "watch" each, and returns true once every machine has resumed since
// the hold. It returns false to fall back to polling when a watch cannot
// start, drops, stalls, or the guest cannot count resumes; it never takes a
// missing update for a resume, so a silent machine is never called resumed.
func waitResumesWatch(ctx context.Context, c *Cluster, held map[string]RelayState, deadline time.Time) bool {
	if os.Getenv("SCRY_NO_WATCH") != "" {
		return false // forced onto the per-call poll (a switch, and an A/B control)
	}
	for _, n := range All {
		if held[n].Resumes < 0 {
			return false // no resume-count to follow; let the poll wait for ready
		}
	}
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var mu sync.Mutex
	latest := map[string]int64{}
	seen := map[string]time.Time{}
	failed := map[string]bool{}
	started := false
	now0 := time.Now()
	for _, n := range All {
		latest[n] = held[n].Resumes
		seen[n] = now0
	}
	for _, name := range All {
		n := name
		rc, stop, err := plat.ExecStream(sctx, c.Machines[n].ID, "/scry", "relayctl", "watch")
		if err != nil {
			mu.Lock()
			failed[n] = true
			mu.Unlock()
			continue
		}
		started = true
		defer stop()
		go func() {
			dec := json.NewDecoder(rc)
			for {
				var st RelayState
				if err := dec.Decode(&st); err != nil {
					mu.Lock()
					failed[n] = true
					mu.Unlock()
					return
				}
				mu.Lock()
				if st.Resumes > latest[n] {
					latest[n] = st.Resumes
				}
				seen[n] = time.Now()
				mu.Unlock()
			}
		}()
	}
	if !started {
		return false
	}
	dropTest := os.Getenv("SCRY_WATCH_DROP") != ""
	const stall = 1500 * time.Millisecond
	t := time.NewTicker(10 * time.Millisecond)
	defer t.Stop()
	for {
		if dropTest {
			// Test hook: abandon the watch mid-cut so the run exercises the
			// fall-back to the per-call poll. Off by default.
			time.Sleep(150 * time.Millisecond)
			return false
		}
		mu.Lock()
		allUp, fell := true, false
		for _, n := range All {
			if failed[n] {
				fell = true
			}
			if latest[n] <= held[n].Resumes {
				allUp = false
				if time.Since(seen[n]) > stall {
					fell = true // the stream went quiet before this machine resumed
				}
			}
		}
		mu.Unlock()
		if allUp {
			return true
		}
		if fell {
			return false // fall back to polling; never guess a resume from silence
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return false
		}
		<-t.C
	}
}

// waitResumesPoll is the per-call fallback: it polls every relay's count until
// every machine has resumed since the hold, or the deadline passes. It returns
// true only on a positive resume on every machine.
func waitResumesPoll(ctx context.Context, c *Cluster, held map[string]RelayState, deadline time.Time) bool {
	t := time.NewTicker(10 * time.Millisecond)
	defer t.Stop()
	for {
		now, err := Relays(ctx, c, "count")
		done := err == nil
		for n, st := range now {
			if st.Resumes < 0 || held[n].Resumes < 0 {
				done = false
				deadline = time.Now() // no count to go by: wait for ready
			} else if st.Resumes <= held[n].Resumes {
				done = false
			}
		}
		if done {
			return true
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return false
		}
		<-t.C
	}
}

// Ledger remembers everything made, so all of it can be removed.
type Ledger struct {
	mu       sync.Mutex
	Machines []string
	Points   []string
	Networks []string
	Disks    []string
}

func (l *Ledger) add(list *[]string, id string) {
	l.mu.Lock()
	*list = append(*list, id)
	l.mu.Unlock()
}

// Cleanup removes every machine, point, disk and network in the ledger.
// Each call has its own time limit, so one stuck removal cannot hold up the
// rest; what could not be removed is reported.
func (l *Ledger) Cleanup(ctx context.Context) error {
	var mu sync.Mutex
	var errs []string
	run := func(args ...string) {
		cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		if _, err := plat.Run(cctx, args...); err != nil {
			mu.Lock()
			errs = append(errs, err.Error())
			mu.Unlock()
		}
	}
	par(len(l.Machines), 8, func(i int) { run("machine", "stop", l.Machines[i], "--force", "--wait") })
	par(len(l.Machines), 8, func(i int) { run("machine", "remove", l.Machines[i]) })
	par(len(l.Points), 8, func(i int) { run("point", "remove", l.Points[i]) })
	// Copies before what they were copied from: newest first.
	disks := l.Disks
	if len(disks) > 1 {
		par(len(disks)-1, 8, func(i int) { run("disk", "remove", disks[len(disks)-1-i]) })
	}
	if len(disks) > 0 {
		run("disk", "remove", disks[0])
	}
	par(len(l.Networks), 8, func(i int) { run("network", "remove", l.Networks[i]) })
	if len(errs) > 0 {
		return fmt.Errorf("cleanup: %d of %d removals failed: %s", len(errs),
			len(l.Machines)*2+len(l.Points)+len(l.Disks)+len(l.Networks), strings.Join(errs, "; "))
	}
	return nil
}

// Remove takes one cluster's machines, their disks and its network away at
// once, and drops them from the ledger.
func (l *Ledger) Remove(ctx context.Context, c *Cluster) {
	sub := &Ledger{Networks: []string{c.Network}}
	for _, m := range c.Machines {
		sub.Machines = append(sub.Machines, m.ID)
		for _, d := range m.Shape.Devices {
			if d.Kind == "block" && d.Disk != "" {
				sub.Disks = append(sub.Disks, d.Disk)
			}
		}
	}
	sub.Cleanup(ctx)
	gone := map[string]bool{}
	for _, id := range append(append(append([]string{}, sub.Machines...), sub.Disks...), sub.Networks...) {
		gone[id] = true
	}
	keep := func(ids []string) []string {
		var out []string
		for _, id := range ids {
			if !gone[id] {
				out = append(out, id)
			}
		}
		return out
	}
	l.mu.Lock()
	l.Machines, l.Disks, l.Networks = keep(l.Machines), keep(l.Disks), keep(l.Networks)
	l.mu.Unlock()
}

// Cluster is one set of machines on one network.
type Cluster struct {
	Name     string
	Network  string
	Machines map[string]plat.Machine // by name: n1, n2, n3, c
	Cut      CutCheck                // for a copy: the check of the points it started from
}

// Config for the origin cluster.
type Config struct {
	Prefix string // name prefix for everything made
	Store  string // path of the store's server binary here
	Self   string // path of the scry binary here, for the client machine
	Memory string
	Extra  string // more flags for the store's server, such as timing
}

// Target is what the cluster runs: etcd, nats (JetStream), rqlite, openbao or vault.
var Target = "etcd"

const waitStart = "while [ ! -x /start ]; do sleep 0.1; done; exec /start"

// The store and the client reach n1, n2 and n3 through the relay on their
// own machine: each name points at a local address, 127.0.2.N, where the
// relay listens and passes bytes on to the real machine. Each member has
// ports of its own (peer 238N, client 239N) so a member's listener and the
// relays on its machine never want the same port.
const hosts = `cat >> /etc/hosts <<EOF
127.0.2.1 n1
127.0.2.2 n2
127.0.2.3 n3
EOF
`

// Endpoints are the client URLs, by name.
const Endpoints = "http://n1:2391,http://n2:2392,http://n3:2393"

// relayLine starts the relay for every member but self (0 for none).
func relayLine(self int) string {
	var routes []string
	for i := 1; i <= 3; i++ {
		if i != self {
			routes = append(routes, fmt.Sprintf("127.0.2.%d=real-n%d", i, i))
		}
	}
	in := ""
	if self > 0 {
		// The member listens on loopback only; everything from other
		// machines reaches it through this relay, which counts it.
		in = fmt.Sprintf(" --inbound %d=%d,%d=%d", 2380+self, 12380+self, 2390+self, 12390+self)
	}
	return fmt.Sprintf("/scry relay --routes %s --bases 2380,2390%s > /relay.log 2>&1 &\n", strings.Join(routes, ","), in)
}

func startScript(name, extra string) string {
	if Target == "nats" {
		return natsScript(name, extra)
	}
	if Target == "rqlite" {
		return sqlScript(name, extra)
	}
	if Target == "openbao" || Target == "vault" {
		return baoScript(name, extra)
	}
	i := int(name[1] - '0')
	var peers []string
	for j, m := range Members {
		peers = append(peers, fmt.Sprintf("%s=http://%s:%d", m, m, 2381+j))
	}
	return fmt.Sprintf(`#!/bin/sh
`+hosts+relayLine(i)+`# The store runs as a child, so a fault can kill it and it comes back,
# with the machine, its kernel and its page cache still up.
while :; do /store --name %[1]s --data-dir /data \
  --listen-client-urls http://127.0.0.1:1%[3]d --advertise-client-urls http://%[1]s:%[3]d \
  --listen-peer-urls http://127.0.0.1:1%[4]d --initial-advertise-peer-urls http://%[1]s:%[4]d \
  --initial-cluster %[2]s --initial-cluster-state new --initial-cluster-token scry %[5]s \
  >> /store.log 2>&1
  [ -e /store.hold ] && while [ -e /store.hold ]; do sleep 0.05; done
  sleep 0.1
done
`, name, strings.Join(peers, ","), 2390+i, 2380+i, extra)
}

// Origin builds the first cluster and waits until it is healthy.
func Origin(ctx context.Context, cfg Config, l *Ledger) (*Cluster, error) {
	net, err := plat.NetworkCreate(ctx, cfg.Prefix+"-origin")
	if err != nil {
		return nil, err
	}
	l.add(&l.Networks, net)
	base, err := plat.DiskFromImage(ctx, image, cfg.Prefix+"-base")
	if err != nil {
		return nil, err
	}
	l.add(&l.Disks, base)
	c := &Cluster{Name: "origin", Network: net, Machines: map[string]plat.Machine{}}
	tmp, err := os.MkdirTemp("", "scry-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	var mu sync.Mutex
	errs := make([]error, len(All))
	par(len(All), 4, func(i int) {
		name := All[i]
		disk, err := plat.DiskCopy(ctx, base, fmt.Sprintf("%s-%s-boot", cfg.Prefix, name))
		if err != nil {
			errs[i] = err
			return
		}
		l.add(&l.Disks, disk)
		m, err := plat.MachineCreate(ctx, plat.Spec{
			Name: cfg.Prefix + "-" + name, Disk: disk, CPUs: 1, Memory: cfg.Memory,
			Network: net, KnownAs: []string{name, "real-" + name}, Args: []string{"sh", "-c", waitStart},
			On: workerFor(i, 0),
		})
		if m.ID != "" && err != nil {
			l.add(&l.Machines, m.ID)
		}
		if err != nil {
			errs[i] = err
			return
		}
		l.add(&l.Machines, m.ID)
		mu.Lock()
		c.Machines[name] = m
		mu.Unlock()
		script := filepath.Join(tmp, "start-"+name)
		if err := plat.WriteFile(ctx, m.ID, "/scry", cfg.Self, "755"); err != nil {
			errs[i] = err
			return
		}
		if name == "c" {
			os.WriteFile(script, []byte("#!/bin/sh\n"+hosts+relayLine(0)+"exec sleep 2147483647\n"), 0o755)
		} else {
			for _, l := range HostLibs() {
				if err := plat.WriteFile(ctx, m.ID, l[0], l[1], "755"); err != nil {
					errs[i] = err
					return
				}
			}
			if err := plat.WriteFile(ctx, m.ID, "/store", cfg.Store, "755"); err != nil {
				errs[i] = err
				return
			}
			os.WriteFile(script, []byte(startScript(name, cfg.Extra)), 0o755)
		}
		errs[i] = plat.WriteFile(ctx, m.ID, "/start", script, "755")
	})
	for _, err := range errs {
		if err != nil {
			return c, err
		}
	}
	return c, nil
}

// Cut is one consistent capture of every machine of a cluster.
type Cut struct {
	Points    map[string]plat.Point
	Old       []string // the original machines' addresses
	PauseMS   int64    // from the first pause call to every machine paused
	CaptureMS int64    // capturing all of them, in parallel
	ResumeMS  int64
	HeldMS    int64 // how long the machines were paused, end to end
	ReadyMS   int64 // from the first pause until every point was ready
	StillMS   int64 // how long the relays held traffic between machines
	HoldMS    int64 // asking every relay to hold
	Signal    bool  // traffic went once every machine had resumed from its capture, before the points were ready
	Origin    CutCheck
}

// Workers are the platform's workers. With more than one, members of a
// cluster are spread over them, and every member of a copy starts on another
// worker than the one its original ran on, so the cut and the copy cross a
// real network.
var Workers []string

func workerFor(member, shift int) string {
	if len(Workers) < 2 {
		return ""
	}
	return Workers[(member+shift)%len(Workers)]
}

// Unsafe takes cuts the plain way: pause all, capture all, resume at once,
// without holding the relays or waiting for the points. It is there to show
// that the cut check catches what that way can get wrong.
var Unsafe bool

// TakeCut holds the traffic between machines, pauses every machine,
// captures each, waits until every point is ready, resumes them, and lets
// the traffic go. Resuming only once every point is ready means no machine
// can run on before its own point is fixed; holding the relays means the
// byte counts in the points can be compared afterwards, in every copy.
func TakeCut(ctx context.Context, c *Cluster, name string, l *Ledger) (*Cut, error) {
	cut := &Cut{Points: map[string]plat.Point{}}
	names := All
	for _, n := range names {
		cut.Old = append(cut.Old, c.Machines[n].Address("eth0"))
	}
	errs := make([]error, len(names))
	if Unsafe {
		return takeUnsafe(ctx, c, name, l, cut)
	}
	h0 := time.Now()
	held, err := Relays(ctx, c, "hold")
	if err != nil {
		Relays(ctx, c, "release")
		return nil, err
	}
	cut.HoldMS = time.Since(h0).Milliseconds()
	cut.Origin = Check(held)
	defer func() {
		if cut.StillMS == 0 {
			Relays(context.Background(), c, "release")
			cut.StillMS = time.Since(h0).Milliseconds()
		}
	}()
	start := time.Now()
	if PauseCut {
		par(len(names), len(names), func(i int) {
			_, errs[i] = plat.Do(ctx, "pause", c.Machines[names[i]].ID)
		})
	}
	paused := time.Now()
	if err := first(errs); err != nil {
		return nil, err
	}
	var mu sync.Mutex
	par(len(names), len(names), func(i int) {
		p, err := plat.CaptureStart(ctx, c.Machines[names[i]].ID, fmt.Sprintf("%s-%s", name, names[i]))
		errs[i] = err
		if err == nil {
			l.add(&l.Points, p.ID)
			mu.Lock()
			cut.Points[names[i]] = p
			mu.Unlock()
		}
	})
	captured := time.Now()
	if err := first(errs); err != nil {
		if PauseCut {
			par(len(names), len(names), func(i int) { plat.Do(ctx, "resume", c.Machines[names[i]].ID) })
		}
		return cut, err
	}
	if !EarlyRelease && !PauseCut && !WaitReady {
		// virtax stops a machine to take its capture and resumes it after;
		// its guest module counts each resume. Once every machine has
		// resumed since the hold, every point's instant is fixed, inside
		// the hold: traffic can go while virtax stores the points. Scry
		// follows the resume-count over one long-lived "watch" per machine,
		// not a fresh `machine exec` every 10 ms. If a watch will not start,
		// drops, stalls, or the guest cannot count resumes, it falls back to
		// polling each relay, and never takes a missing update for a resume.
		deadline := time.Now().Add(10 * time.Second)
		signaled := waitResumesWatch(ctx, c, held, deadline)
		if !signaled {
			signaled = waitResumesPoll(ctx, c, held, deadline)
		}
		if signaled {
			cut.Signal = true
			Relays(context.Background(), c, "release")
			cut.StillMS = time.Since(h0).Milliseconds()
		}
	}
	if EarlyRelease && !PauseCut {
		// Let traffic go once every capture call has returned. Under load
		// the cut check finds such cuts inconsistent: a capture call can
		// return before its point's instant is fixed. Kept to show that.
		Relays(context.Background(), c, "release")
		cut.StillMS = time.Since(h0).Milliseconds()
	}
	par(len(names), len(names), func(i int) {
		p, err := plat.PointWait(ctx, cut.Points[names[i]].ID)
		errs[i] = err
		mu.Lock()
		cut.Points[names[i]] = p
		mu.Unlock()
	})
	ready := time.Now()
	werr := first(errs)
	if !PauseCut && cut.StillMS == 0 {
		// The points are fixed only once ready: until then the relays hold,
		// and that alone keeps the four points one instant. The machines
		// run on meanwhile; only traffic between them waits.
		Relays(context.Background(), c, "release")
		cut.StillMS = time.Since(h0).Milliseconds()
	}
	if PauseCut {
		// Resume only once every point is ready.
		par(len(names), len(names), func(i int) {
			_, errs[i] = plat.Do(ctx, "resume", c.Machines[names[i]].ID)
		})
	}
	resumed := time.Now()
	cut.PauseMS = paused.Sub(start).Milliseconds()
	cut.CaptureMS = captured.Sub(paused).Milliseconds()
	cut.ReadyMS = ready.Sub(start).Milliseconds()
	cut.ResumeMS = resumed.Sub(ready).Milliseconds()
	cut.HeldMS = resumed.Sub(start).Milliseconds()
	if !PauseCut {
		cut.HeldMS = 0 // the machines were never paused
	}
	if werr != nil {
		return cut, werr
	}
	return cut, first(errs)
}

// PauseCut takes the checked cut with the machines paused from before the
// first capture until every point is ready, as Scry first did. Without it
// only the relays hold, until every point is ready.
var PauseCut bool

// WaitReady holds the relays until every point is ready, not just until
// every machine has resumed from its capture.
var WaitReady bool

// EarlyRelease lets traffic go as soon as every capture call has returned,
// before the points are ready: faster, and caught inconsistent under load.
var EarlyRelease bool

// Copy starts a whole copy of the cluster from the cut, on a new network.
func Copy(ctx context.Context, cut *Cut, prefix string, k int, l *Ledger) (*Cluster, time.Duration, error) {
	start := time.Now()
	name := fmt.Sprintf("%s-copy%02d", prefix, k)
	net, err := plat.NetworkCreate(ctx, name)
	if err != nil {
		return nil, 0, err
	}
	l.add(&l.Networks, net)
	c := &Cluster{Name: name, Network: net, Machines: map[string]plat.Machine{}}
	var mu sync.Mutex
	errs := make([]error, len(All))
	par(len(All), len(All), func(i int) {
		n := All[i]
		p := cut.Points[n]
		disk, err := plat.DiskCopy(ctx, p.Boot(), fmt.Sprintf("%s-%s-boot", name, n))
		if err != nil {
			errs[i] = err
			return
		}
		l.add(&l.Disks, disk)
		m, err := plat.MachineCreate(ctx, plat.Spec{
			Name: name + "-" + n, Disk: disk, Point: p.ID, Network: net, KnownAs: []string{n, "real-" + n},
			On: workerFor(i, 1),
		})
		if m.ID != "" && err != nil {
			l.add(&l.Machines, m.ID)
		}
		if err != nil {
			errs[i] = err
			return
		}
		l.add(&l.Machines, m.ID)
		mu.Lock()
		c.Machines[n] = m
		mu.Unlock()
		// Machines of one copy come up one by one; hold each still until
		// all are up, so no member runs long alone and loses its leader.
		if _, err := plat.Do(ctx, "pause", m.ID); err != nil {
			errs[i] = err
			return
		}
	})
	if err := first(errs); err != nil {
		return c, time.Since(start), err
	}
	par(len(All), len(All), func(i int) {
		_, errs[i] = plat.Do(ctx, "resume", c.Machines[All[i]].ID)
	})
	if err := first(errs); err != nil {
		return c, time.Since(start), err
	}
	// The copy's relays woke up holding, as they were in the points, kept
	// their counts and let traffic go when they saw the new addresses. The
	// kept counts are the points' counts: check them.
	states, err := Relays(ctx, c, "count")
	if err == nil {
		c.Cut = Check(states)
	}
	return c, time.Since(start), err
}

// Client runs a command in the cluster's client machine.
func (c *Cluster) Client(ctx context.Context, timeout time.Duration, cmd ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return plat.Exec(ctx, c.Machines["c"].ID, cmd...)
}

// Background starts a command in the client machine and returns at once.
func (c *Cluster) Background(ctx context.Context, logfile string, cmd ...string) error {
	q := make([]string, len(cmd))
	for i, a := range cmd {
		q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	line := fmt.Sprintf("nohup %s </dev/null >%s 2>&1 &", strings.Join(q, " "), logfile)
	_, err := c.Client(ctx, 20*time.Second, "sh", "-c", line)
	return err
}

func par(n, limit int, f func(int)) {
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			f(i)
		}(i)
	}
	wg.Wait()
}

// Par runs f for 0..n-1 with at most limit at once.
func Par(n, limit int, f func(int)) { par(n, limit, f) }

func first(errs []error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

// Sorted names of a cluster's machines.
func (c *Cluster) Sorted() []string {
	var n []string
	for k := range c.Machines {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

func takeUnsafe(ctx context.Context, c *Cluster, name string, l *Ledger, cut *Cut) (*Cut, error) {
	names := All
	errs := make([]error, len(names))
	var mu sync.Mutex
	start := time.Now()
	par(len(names), len(names), func(i int) { _, errs[i] = plat.Do(ctx, "pause", c.Machines[names[i]].ID) })
	if err := first(errs); err != nil {
		return cut, err
	}
	par(len(names), len(names), func(i int) {
		p, err := plat.CaptureStart(ctx, c.Machines[names[i]].ID, fmt.Sprintf("%s-%s", name, names[i]))
		errs[i] = err
		if err == nil {
			l.add(&l.Points, p.ID)
			mu.Lock()
			cut.Points[names[i]] = p
			mu.Unlock()
		}
	})
	par(len(names), len(names), func(i int) { plat.Do(ctx, "resume", c.Machines[names[i]].ID) })
	cut.HeldMS = time.Since(start).Milliseconds()
	if err := first(errs); err != nil {
		return cut, err
	}
	par(len(names), len(names), func(i int) {
		p, err := plat.PointWait(ctx, cut.Points[names[i]].ID)
		errs[i] = err
		mu.Lock()
		cut.Points[names[i]] = p
		mu.Unlock()
	})
	cut.ReadyMS = time.Since(start).Milliseconds()
	return cut, first(errs)
}

// natsScript runs a JetStream server on the same ports as the store would
// have, so the relays need not know which one it is. extra goes into the
// jetstream block of its config, such as "sync_interval: always".
func natsScript(name, extra string) string {
	i := int(name[1] - '0')
	return fmt.Sprintf(`#!/bin/sh
`+hosts+relayLine(i)+`cat > /nats.conf <<CONF
server_name: %[1]s
listen: 127.0.0.1:1%[2]d
client_advertise: "%[1]s:%[2]d"
jetstream { store_dir: /data
%[4]s
}
cluster { name: scry, listen: 127.0.0.1:1%[3]d, advertise: "%[1]s:%[3]d",
  routes: [nats://n1:2381, nats://n2:2382, nats://n3:2383] }
CONF
while :; do /store -c /nats.conf >> /store.log 2>&1
  [ -e /store.hold ] && while [ -e /store.hold ]; do sleep 0.05; done
  sleep 0.1
done
`, name, 2390+i, 2380+i, extra)
}

// sqlScript runs the replicated SQLite store on the same ports as the
// others: its log traffic on 238x and its HTTP API on 239x, both through
// the relay. It is built against glibc, so it runs through the loader
// copied in beside it; the store's pid is kept for the kill fault.
func sqlScript(name, extra string) string {
	i := int(name[1] - '0')
	return fmt.Sprintf(`#!/bin/sh
`+hosts+relayLine(i)+`while :; do /lib.d/ld-linux-x86-64.so.2 --library-path /lib.d /store -node-id %[1]s \
  -http-addr 127.0.0.1:1%[2]d -http-adv-addr %[1]s:%[2]d \
  -raft-addr 127.0.0.1:1%[3]d -raft-adv-addr %[1]s:%[3]d \
  -bootstrap-expect 3 -join n1:2381,n2:2382,n3:2383 %[4]s /data >> /store.log 2>&1 &
  echo $! > /store.pid; wait $!
  [ -e /store.hold ] && while [ -e /store.hold ]; do sleep 0.05; done
  sleep 0.1
done
`, name, 2390+i, 2380+i, extra)
}

// baoScript runs the secrets store with its Raft storage: its API on 239x
// and its cluster port (Raft and requests passed to the active member) on
// 238x, both through the relay. It unseals itself with a fixed key (this is
// a test cluster), and every read is served by the active member, so that
// it is meant to be current. extra is added to its config file.
func baoScript(name, extra string) string {
	i := int(name[1] - '0')
	// OpenBao unseals itself with a fixed key (a static seal). Vault has no
	// such seal: the client initialises it with one key share and unseals
	// every member, and again whenever one starts sealed (BaoUp).
	seal := "seal \"static\" {\n  current_key_id = \"k1\"\n  current_key = \"file:///seal.key\"\n}\n"
	standbyReads := "disable_standby_reads = true\n"
	unseal := ""
	if Target == "vault" {
		seal, standbyReads = "", ""
		unseal = fmt.Sprintf("/scry unseal --addr http://127.0.0.1:1%d --key /unseal.key > /unseal.log 2>&1 &\n", 2390+i)
	}
	return fmt.Sprintf(`#!/bin/sh
`+hosts+relayLine(i)+`printf %%s 0123456789abcdef0123456789abcdef > /seal.key
mkdir -p /data
cat > /bao.hcl <<CONF
storage "raft" {
  path = "/data"
  node_id = "%[1]s"
  retry_join { leader_api_addr = "http://n1:2391" }
  retry_join { leader_api_addr = "http://n2:2392" }
  retry_join { leader_api_addr = "http://n3:2393" }
}
listener "tcp" {
  address = "127.0.0.1:1%[2]d"
  cluster_address = "127.0.0.1:1%[3]d"
  tls_disable = true
}
%[5]sapi_addr = "http://%[1]s:%[2]d"
cluster_addr = "http://%[1]s:%[3]d"
disable_mlock = true
%[6]s%[4]s
CONF
%[7]swhile :; do /store server -config /bao.hcl >> /store.log 2>&1 &
  echo $! > /store.pid; wait $!
  [ -e /store.hold ] && while [ -e /store.hold ]; do sleep 0.05; done
  sleep 0.1
done
`, name, 2390+i, 2380+i, extra, seal, standbyReads, unseal)
}

// HostLibs are files copied from this host into every member of a store
// that needs them (path inside the machine, path here).
func HostLibs() [][2]string {
	if Target != "rqlite" {
		return nil
	}
	return [][2]string{
		{"/lib.d/ld-linux-x86-64.so.2", "/lib64/ld-linux-x86-64.so.2"},
		{"/lib.d/libc.so.6", "/lib/x86_64-linux-gnu/libc.so.6"},
		{"/lib.d/libm.so.6", "/lib/x86_64-linux-gnu/libm.so.6"},
	}
}

// TargetEndpoints are the client URLs for the target.
func TargetEndpoints() string {
	if Target == "nats" {
		return "nats://n1:2391,nats://n2:2392,nats://n3:2393"
	}
	return Endpoints
}
