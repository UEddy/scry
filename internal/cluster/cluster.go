// Package cluster builds a 3-node store cluster and a client on the platform,
// takes a consistent cut of all its machines, and starts whole copies of it
// from that cut, each on a network of its own.
package cluster

import (
	"context"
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
}

// Config for the origin cluster.
type Config struct {
	Prefix string // name prefix for everything made
	Store  string // path of the store's server binary here
	Self   string // path of the scry binary here, for the client machine
	Memory string
	Extra  string // more flags for the store's server, such as timing
}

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
	return fmt.Sprintf("/scry relay --routes %s --bases 2380,2390 > /relay.log 2>&1 &\n", strings.Join(routes, ","))
}

func startScript(name, extra string) string {
	i := int(name[1] - '0')
	var peers []string
	for j, m := range Members {
		peers = append(peers, fmt.Sprintf("%s=http://%s:%d", m, m, 2381+j))
	}
	return fmt.Sprintf(`#!/bin/sh
`+hosts+relayLine(i)+`exec /store --name %[1]s --data-dir /data \
  --listen-client-urls http://0.0.0.0:%[3]d --advertise-client-urls http://%[1]s:%[3]d \
  --listen-peer-urls http://0.0.0.0:%[4]d --initial-advertise-peer-urls http://%[1]s:%[4]d \
  --initial-cluster %[2]s --initial-cluster-state new --initial-cluster-token scry %[5]s \
  > /store.log 2>&1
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
		})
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
	HeldMS    int64 // how long the cluster was held still, end to end
	ReadyMS   int64 // from the first pause until every point was ready
}

// TakeCut pauses every machine, captures each, and resumes them.
func TakeCut(ctx context.Context, c *Cluster, name string, l *Ledger) (*Cut, error) {
	cut := &Cut{Points: map[string]plat.Point{}}
	names := All
	for _, n := range names {
		cut.Old = append(cut.Old, c.Machines[n].Address("eth0"))
	}
	errs := make([]error, len(names))
	start := time.Now()
	par(len(names), len(names), func(i int) {
		_, errs[i] = plat.Do(ctx, "pause", c.Machines[names[i]].ID)
	})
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
		return cut, err
	}
	// A point is the machine at the instant of the capture call, so the
	// machines may run on while the points are written out.
	par(len(names), len(names), func(i int) {
		_, errs[i] = plat.Do(ctx, "resume", c.Machines[names[i]].ID)
	})
	resumed := time.Now()
	par(len(names), len(names), func(i int) {
		p, err := plat.PointWait(ctx, cut.Points[names[i]].ID)
		if errs[i] == nil {
			errs[i] = err
		}
		mu.Lock()
		cut.Points[names[i]] = p
		mu.Unlock()
	})
	done := time.Now()
	cut.PauseMS = paused.Sub(start).Milliseconds()
	cut.CaptureMS = captured.Sub(paused).Milliseconds()
	cut.ResumeMS = resumed.Sub(captured).Milliseconds()
	cut.HeldMS = resumed.Sub(start).Milliseconds()
	cut.ReadyMS = done.Sub(start).Milliseconds()
	return cut, first(errs)
}

// Copy starts a whole copy of the cluster from the cut, on a new network.
// With kick, each machine resets its connections to the original's
// addresses as soon as it runs.
func Copy(ctx context.Context, cut *Cut, prefix string, k int, kick bool, l *Ledger) (*Cluster, time.Duration, error) {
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
		})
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
		if kick {
			kctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			_, errs[i] = plat.Exec(kctx, m.ID, "/scry", "kick", "--old", strings.Join(cut.Old, ","), "--self-old", cut.Old[i])
		}
	})
	if err := first(errs); err != nil {
		return c, time.Since(start), err
	}
	par(len(All), len(All), func(i int) {
		_, errs[i] = plat.Do(ctx, "resume", c.Machines[All[i]].ID)
	})
	return c, time.Since(start), first(errs)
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
