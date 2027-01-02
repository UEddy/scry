package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// relayCmd runs on every machine of the cluster. The store reaches its
// peers by name, and on each machine those names point at local addresses
// where this relay listens; the relay carries the bytes to the relay of the
// real machine. It counts every byte at both ends, which is what checks the
// cut, and it can hold all traffic still while the cut is taken. When the
// machine becomes a copy, its own address changes; the relay sees that at
// once, and every connection carries on, unbroken, to the copy's machines
// (see link.go). The relay does not read, change or reorder the bytes.
func relayCmd(args []string) error {
	fs := flag.NewFlagSet("relay", flag.ExitOnError)
	routes := fs.String("routes", "", "LOCAL=NAME pairs, comma separated, such as 127.0.2.1=real-n1")
	bases := fs.String("bases", "2380,2390", "port bases: a local address 127.0.2.N carries base+N for each base")
	iface := fs.String("iface", "eth0", "the interface whose address change marks a copy")
	every := fs.Duration("every", time.Second, "how often to look at the interface besides address change notices")
	inbound := fs.String("inbound", "", "PORT=LOCALPORT pairs: listen on PORT on every address (or on HOST:PORT) and pass to 127.0.0.1:LOCALPORT")
	loopWires := fs.Bool("loopback-wires", false, "count wires on loopback as between machines (testing on one host)")
	schedRec := fs.String("schedule-record", "", "off by default: record the post-cut inter-machine frame timeline to this file")
	schedRep := fs.String("schedule-replay", "", "off by default: pace post-cut frames onto the timeline in this file, and write a stay-in-step report beside it")
	schedCap := fs.Duration("schedule-cap", 200*time.Millisecond, "the most one frame is held waiting for its turn when replaying a schedule")
	fs.Parse(args)
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	r := &relay{stats: map[*connStat]struct{}{}, links: map[string]*link{}, wiresOnLoopback: *loopWires}
	switch {
	case *schedRec != "":
		r.sched, r.schedDump = newSched(schedRecord, *schedCap), *schedRec
	case *schedRep != "":
		r.sched, r.schedDump = newSched(schedReplay, *schedCap), *schedRep+".report"
		if err := r.sched.load(*schedRep); err != nil {
			log.Printf("schedule: load %s: %v", *schedRep, err)
		}
	}
	if r.sched != nil {
		go r.dumpSchedule()
	}
	go r.control()
	go r.watchResumes()
	if *inbound != "" {
		for _, pair := range strings.Split(*inbound, ",") {
			port, local, ok := strings.Cut(pair, "=")
			if !ok {
				return fmt.Errorf("bad inbound %q", pair)
			}
			addr := port
			if !strings.Contains(port, ":") {
				addr = ":" + port
			}
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				return err
			}
			go r.serveIn(ln, "127.0.0.1:"+local, channelOf(port[strings.LastIndex(port, ":")+1:]))
		}
	}
	for _, pair := range strings.Split(*routes, ",") {
		if pair == "" {
			continue
		}
		local, name, ok := strings.Cut(pair, "=")
		if !ok {
			return fmt.Errorf("bad route %q", pair)
		}
		ip := net.ParseIP(local).To4()
		if ip == nil {
			return fmt.Errorf("bad local address %q", local)
		}
		for _, b := range strings.Split(*bases, ",") {
			var base int
			fmt.Sscan(b, &base)
			port := fmt.Sprint(base + int(ip[3]))
			ln, err := net.Listen("tcp", net.JoinHostPort(local, port))
			if err != nil {
				return err
			}
			go r.serve(ln, net.JoinHostPort(name, port))
		}
	}
	last := addrs(*iface)
	log.Printf("relay up; %s has %s", *iface, last)
	// The kernel tells us when an address changes; a slow tick is the
	// backstop. No busy polling: many machines share few processors.
	wake := make(chan struct{}, 1)
	go watchAddrs(wake)
	go func() {
		for range time.Tick(*every) {
			select {
			case wake <- struct{}{}:
			default:
			}
		}
	}()
	for range wake {
		now := addrs(*iface)
		if now != last && now != "" {
			n := r.carryOn()
			// A copy wakes up holding, as its point was taken. Its counts are
			// kept (carryOn saved them), so let traffic go at once: the
			// copy's machines should find each other without waiting for us.
			r.hmu.Lock()
			if r.held {
				if r.sched != nil {
					// A copy's post-cut timeline starts the moment it lets
					// traffic flow again, which for a copy is here, not in
					// control() — the address change is its release.
					r.sched.begin(time.Now())
				}
				r.held = false
				r.gate.Unlock()
			}
			r.hmu.Unlock()
			log.Printf("%s changed from %s to %s: carrying %d connections on", *iface, last, now, n)
			os.WriteFile("/relay.generation", []byte(now+"\n"), 0o644)
			last = now
		}
	}
	return nil
}

type relay struct {
	mu    sync.Mutex
	stats map[*connStat]struct{}
	links map[string]*link // by key, for wires that come to carry a stream on
	ended map[string]time.Time

	// How the links fared when wires were lost: carried on, bytes sent
	// again from what was kept, and links that could not carry on.
	resumed, resent, lost atomic.Int64
	// The machine's count of resumes, as virtax's guest module tells it in
	// the kernel log: it goes up once the machine runs again after virtax
	// stopped it, as for a capture. After a capture, that says the capture's
	// instant is fixed.
	vmResumes       atomic.Int64
	wiresOnLoopback bool // tests: wires on loopback count as between machines

	// gate is write-locked while the relay holds: no byte is passed on, so
	// the counts below are exactly what each machine has sent and received
	// through the relay, and stay so in a point taken while it holds.
	gate sync.RWMutex
	hmu  sync.Mutex
	held bool

	// holdTo, when set, holds what this machine sends to one peer: data on
	// every link to that peer, or only on one channel of it (the members'
	// own traffic on 238x, or client requests and answers on 239x).
	holdTo atomic.Pointer[holdSpec]
	dead   []*connStat
	fault  atomic.Int32
	delay  atomic.Int64 // added before every write, in nanoseconds
	atCut  []statView   // the counts kept when a copy's relay dropped its connections while holding

	// sched, when set (off by default), records or replays the order and
	// timing of the inter-machine frames after the cut releases, so copies of
	// one moment drift apart more slowly. schedDump is where it writes its
	// record or its stay-in-step report. See schedule.go.
	sched     *sched
	schedDump string
}

// connStat counts one relayed connection. Key is the TCP connection between
// machines as "from>to", the same on both ends: the dialing side's local
// address and the listening side's.
type connStat struct {
	key, dir   string // dir: out (this side dialed) or in (it was dialed)
	sent, recv atomic.Int64
	l          *link
}

// Network faults the relay can put on its machine.
const (
	faultNone    = 0
	faultIsolate = 1 // no connection to or from other machines
	faultDeafen  = 2 // nothing from other machines gets in; this machine still dials out
)

// cut closes the relayed connections a fault forbids.
func (r *relay) cut(mode int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for s := range r.stats {
		if loopbackKey(s.key) {
			continue
		}
		if mode == faultIsolate || (mode == faultDeafen && s.dir == "in") {
			if s.l != nil {
				go s.l.finish()
			}
			n++
		}
	}
	return n
}

func loopbackKey(k string) bool { return strings.HasPrefix(k, "127.") }

// holdSpec is what "hold-to=PEER[/CHANNEL]" names.
type holdSpec struct {
	peer    string          // n1, n2, n3 or c
	channel string          // "", "peer" or "client"
	ips     map[string]bool // the peer's addresses now
}

func parseHold(v string) *holdSpec {
	if v == "" {
		return nil
	}
	peer, ch, _ := strings.Cut(v, "/")
	h := &holdSpec{peer: peer, channel: ch, ips: map[string]bool{}}
	if addrs, err := net.LookupHost("real-" + peer); err == nil {
		for _, a := range addrs {
			h.ips[a] = true
		}
	}
	return h
}

// channelOf says which channel a port carries: the stores take their own
// traffic on 238x and clients on 239x.
func channelOf(port string) string {
	switch {
	case strings.HasPrefix(port, "238"), strings.HasPrefix(port, "1238"):
		return "peer"
	case strings.HasPrefix(port, "239"), strings.HasPrefix(port, "1239"):
		return "client"
	}
	return ""
}

// holding says whether data on this link toward its peer is held now.
func (r *relay) holding(l *link) bool {
	h := r.holdTo.Load()
	if h == nil {
		return false
	}
	if h.channel != "" && h.channel != l.channel {
		return false
	}
	if l.dialer {
		host, _, _ := net.SplitHostPort(l.target)
		return host == "real-"+h.peer || host == h.peer
	}
	l.mu.Lock()
	w := l.wire
	l.mu.Unlock()
	if w == nil {
		return false
	}
	host, _, _ := net.SplitHostPort(w.RemoteAddr().String())
	return h.ips[host]
}

// refuses says whether a new connection is to be dropped under the fault.
func (r *relay) refuses(dir string, remote net.Addr) bool {
	if strings.HasPrefix(remote.String(), "127.") {
		return false
	}
	switch r.fault.Load() {
	case faultIsolate:
		return true
	case faultDeafen:
		return dir == "in"
	}
	return false
}

type statView struct {
	Key  string `json:"key"`
	Dir  string `json:"dir"`
	Sent int64  `json:"sent"`
	Recv int64  `json:"recv"`
}

type relayState struct {
	Held  bool       `json:"held"`
	AtCut bool       `json:"at_cut"`
	Conns []statView `json:"conns"`
	// Since the relay started: links carried on over a new wire, bytes sent
	// again from what was kept, and links that could not carry on.
	Live    []statView `json:"live"` // the connections now, also after the cut
	Resumes int64      `json:"vm_resumes"`
	Resumed int64      `json:"resumed"`
	Resent  int64      `json:"resent"`
	Lost    int64      `json:"lost"`
}

func (r *relay) views() []statView {
	r.mu.Lock()
	defer r.mu.Unlock()
	var v []statView
	for s := range r.stats {
		v = append(v, statView{s.key, s.dir, s.sent.Load(), s.recv.Load()})
	}
	sort.Slice(v, func(i, j int) bool { return v[i].Key < v[j].Key })
	return v
}

// control answers hold, release and count on a unix socket.
func (r *relay) control() {
	os.Remove(relaySock)
	ln, err := net.Listen("unix", relaySock)
	if err != nil {
		log.Printf("control: %v", err)
		return
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		go func() {
			defer c.Close()
			line, _ := bufio.NewReader(c).ReadString('\n')
			cmd := strings.TrimSpace(line)
			switch {
			case cmd == "isolate" || cmd == "deafen":
				mode := int32(faultIsolate)
				if cmd == "deafen" {
					mode = faultDeafen
				}
				r.fault.Store(mode)
				log.Printf("fault %s: closed %d connections", cmd, r.cut(int(mode)))
			case strings.HasPrefix(cmd, "delay="):
				d, err := time.ParseDuration(strings.TrimPrefix(cmd, "delay="))
				if err == nil {
					r.delay.Store(int64(d))
				}
			case cmd == "carry":
				// What becoming a copy does, without the address change:
				// for testing that every connection carries on.
				log.Printf("carry: carrying %d connections on", r.carryOn())
			case strings.HasPrefix(cmd, "hold-to="):
				r.holdTo.Store(parseHold(strings.TrimPrefix(cmd, "hold-to=")))
			case cmd == "clear":
				r.fault.Store(faultNone)
				r.delay.Store(0)
				r.holdTo.Store(nil)
			}
			switch cmd {
			case "hold":
				r.hmu.Lock()
				if !r.held {
					r.gate.Lock()
					r.held = true
				}
				r.hmu.Unlock()
			case "release":
				r.hmu.Lock()
				if r.held {
					r.held = false
					if r.sched != nil {
						// The post-cut timeline starts the moment traffic flows.
						r.sched.begin(time.Now())
					}
					r.atCut = nil
					r.mu.Lock()
					for _, d := range r.dead {
						delete(r.stats, d)
					}
					r.mu.Unlock()
					r.dead = nil
					r.gate.Unlock()
				}
				r.hmu.Unlock()
			}
			r.hmu.Lock()
			st := relayState{Held: r.held, Resumed: r.resumed.Load(), Resent: r.resent.Load(), Lost: r.lost.Load(), Resumes: r.vmResumes.Load()}
			if r.atCut != nil {
				st.AtCut, st.Conns = true, r.atCut
			}
			r.hmu.Unlock()
			st.Live = r.views()
			if !st.AtCut {
				st.Conns = st.Live
			}
			json.NewEncoder(c).Encode(st)
		}()
	}
}

var relaySock = func() string {
	if s := os.Getenv("SCRY_RELAY_SOCK"); s != "" {
		return s
	}
	return "/scry-relay.sock"
}()

// relayctlCmd sends one command to the machine's relay and prints its state.
func relayctlCmd(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: relayctl hold|release|count|isolate|deafen|delay=D|hold-to=PEER[/peer|client]|clear")
	}
	c, err := net.DialTimeout("unix", relaySock, 2*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	fmt.Fprintln(c, args[0])
	buf := bufio.NewReader(c)
	out, err := buf.ReadString('\n')
	if err != nil && out == "" {
		return err
	}
	fmt.Print(out)
	return nil
}

func (r *relay) addLink(l *link) {
	r.mu.Lock()
	r.stats[l.st] = struct{}{}
	r.links[l.st.key] = l
	r.mu.Unlock()
}

// dropLink forgets a link that ended. While holding, it keeps its counts,
// so the counts stay those of the instant the relay began to hold.
func (r *relay) dropLink(l *link, broke bool) {
	r.hmu.Lock()
	defer r.hmu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.links[l.st.key] == l {
		delete(r.links, l.st.key)
	}
	if !broke {
		// Remembered a while, so a wire that comes to carry it on is told
		// it ended, not that it is unknown.
		if r.ended == nil {
			r.ended = map[string]time.Time{}
		}
		now := time.Now()
		for k, t := range r.ended {
			if now.Sub(t) > time.Minute {
				delete(r.ended, k)
			}
		}
		r.ended[l.st.key] = now
	}
	if r.held {
		r.dead = append(r.dead, l.st)
	} else {
		delete(r.stats, l.st)
	}
}

// carryOn is called when the machine has become a copy: the counts of that
// moment are kept, and every wire, now to an address the copy does not
// have, is dropped for a new one. The programs' connections stay.
func (r *relay) carryOn() int {
	r.hmu.Lock()
	if r.atCut == nil {
		r.atCut = r.views()
	}
	r.hmu.Unlock()
	r.mu.Lock()
	ls := make([]*link, 0, len(r.links))
	for _, l := range r.links {
		if r.wiresOnLoopback || !loopbackKey(l.st.key) {
			ls = append(ls, l)
		}
	}
	r.mu.Unlock()
	for _, l := range ls {
		l.dropWire()
	}
	return len(ls)
}

// serve is the dialing side: this machine's program connects to a local
// address that stands for another machine.
func (r *relay) serve(ln net.Listener, target string) {
	for {
		app, err := ln.Accept()
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		go func() {
			if r.fault.Load() == faultIsolate {
				app.Close()
				return
			}
			wire, err := net.DialTimeout("tcp", target, 2*time.Second)
			if err != nil {
				app.Close()
				return
			}
			key := wire.LocalAddr().String() + ">" + wire.RemoteAddr().String()
			rd, rep, err := greet(wire, hello{Key: key})
			if err != nil || rep.Known {
				wire.Close()
				app.Close()
				return
			}
			l := newLink(r, &connStat{key: key, dir: "out"}, app, true, target)
			_, tport, _ := net.SplitHostPort(target)
			l.channel = channelOf(tport)
			l.start(wire, rd)
		}()
	}
}

// serveIn is the listening side: another machine's relay dials in, for a
// new stream or to carry an old one on.
func (r *relay) serveIn(ln net.Listener, target, channel string) {
	for {
		wire, err := ln.Accept()
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		go func() {
			if a, ok := wire.RemoteAddr().(*net.TCPAddr); ok && a.IP.IsLoopback() && !r.wiresOnLoopback {
				// A member dialing its own name (some stores do, to count
				// themselves in): it never leaves the machine, so it is not
				// counted, held or faulted; it is passed straight through.
				local, err := net.Dial("tcp", target)
				if err != nil {
					wire.Close()
					return
				}
				go func() { io.Copy(local, wire); local.Close() }()
				io.Copy(wire, local)
				wire.Close()
				return
			}
			if r.refuses("in", wire.RemoteAddr()) {
				wire.Close()
				return
			}
			rd, h, err := answer(wire)
			if err != nil {
				wire.Close()
				return
			}
			r.mu.Lock()
			old := r.links[h.Key]
			r.mu.Unlock()
			if old != nil && h.Again {
				recv, ok := old.detach()
				if !ok || reply(wire, helloReply{Known: true, Recv: recv}) != nil {
					wire.Close()
					return
				}
				old.attach(wire, rd, h.Recv)
				return
			}
			if h.Again {
				// A stream this end does not know (it began again), or one
				// whose program here closed it: say so, and the other end
				// closes its program's connection.
				r.mu.Lock()
				_, ended := r.ended[h.Key]
				r.mu.Unlock()
				reply(wire, helloReply{Known: false, Ended: ended})
				wire.Close()
				return
			}
			app, err := net.DialTimeout("tcp", target, 2*time.Second)
			if err != nil {
				wire.Close()
				return
			}
			if reply(wire, helloReply{Known: false}) != nil {
				wire.Close()
				app.Close()
				return
			}
			l := newLink(r, &connStat{key: h.Key, dir: "in"}, app, false, "")
			l.channel = channel
			l.start(wire, rd)
		}()
	}
}

// dumpSchedule writes the recorded timeline (record mode) or the stay-in-step
// report (replay mode) to schedDump every half second while the relay runs, so
// the orchestrator can collect it after the copies settle. Started only when a
// schedule flag is set, so it is off in a normal run.
func (r *relay) dumpSchedule() {
	for range time.Tick(500 * time.Millisecond) {
		if r.sched.mode == schedRecord {
			r.sched.save(r.schedDump)
			continue
		}
		rep := struct {
			InStep float64        `json:"in_step"`
			Stayed map[string]int `json:"stayed"`
			Leaves []string       `json:"leaves"`
		}{r.sched.inStep(), r.sched.stayed(), r.sched.leaves()}
		if b, err := json.MarshalIndent(rep, "", "  "); err == nil {
			os.WriteFile(r.schedDump, b, 0o644)
		}
	}
}

var resumedLine = regexp.MustCompile(`resumed (\d+): clock`)

// watchResumes reads the kernel log for the guest module's word that the
// machine was resumed, and keeps the highest count seen.
func (r *relay) watchResumes() {
	f, err := os.Open("/dev/kmsg")
	if err != nil {
		log.Printf("kernel log: %v; resumes are not counted", err)
		r.vmResumes.Store(-1)
		return
	}
	defer f.Close()
	buf := make([]byte, 8192)
	for {
		n, err := f.Read(buf) // one record per read
		if err != nil {
			if errors.Is(err, syscall.EPIPE) {
				continue // records were overwritten before we read them
			}
			log.Printf("kernel log: %v", err)
			return
		}
		if m := resumedLine.FindSubmatch(buf[:n]); m != nil {
			var v int64
			fmt.Sscan(string(m[1]), &v)
			for {
				old := r.vmResumes.Load()
				if v <= old || r.vmResumes.CompareAndSwap(old, v) {
					break
				}
			}
		}
	}
}

// addrs is the interface's IPv4 addresses, sorted and joined.
func addrs(name string) string {
	ifc, err := net.InterfaceByName(name)
	if err != nil {
		return ""
	}
	as, err := ifc.Addrs()
	if err != nil {
		return ""
	}
	var out []string
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			out = append(out, n.IP.String())
		}
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

// watchAddrs sends on wake whenever the kernel reports an IPv4 address
// being added or removed.
func watchAddrs(wake chan<- struct{}) {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW, unix.NETLINK_ROUTE)
	if err != nil {
		log.Printf("netlink: %v; falling back to ticks", err)
		return
	}
	if err := unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK, Groups: unix.RTMGRP_IPV4_IFADDR}); err != nil {
		log.Printf("netlink bind: %v; falling back to ticks", err)
		return
	}
	buf := make([]byte, 1<<16)
	for {
		if _, _, err := unix.Recvfrom(fd, buf, 0); err != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		select {
		case wake <- struct{}{}:
		default:
		}
	}
}
