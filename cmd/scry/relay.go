package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
)

// relayCmd runs on every machine of the cluster. The store reaches its
// peers by name, and on each machine those names point at local addresses
// where this relay listens; the relay passes the bytes on to the real
// machine. When the machine becomes a copy, its own address changes; the
// relay sees that within a few milliseconds and closes every connection it
// carries, so the store dials again at once and reaches the copy's machines
// instead of waiting for its timeouts on connections to the original's
// addresses, which do not exist on the copy's network. The relay only
// forwards bytes: it does not read, change or reorder them.
func relayCmd(args []string) error {
	fs := flag.NewFlagSet("relay", flag.ExitOnError)
	routes := fs.String("routes", "", "LOCAL=NAME pairs, comma separated, such as 127.0.2.1=real-n1")
	bases := fs.String("bases", "2380,2390", "port bases: a local address 127.0.2.N carries base+N for each base")
	iface := fs.String("iface", "eth0", "the interface whose address change marks a copy")
	every := fs.Duration("every", time.Second, "how often to look at the interface besides address change notices")
	inbound := fs.String("inbound", "", "PORT=LOCALPORT pairs: listen on PORT on every address and pass to 127.0.0.1:LOCALPORT")
	fs.Parse(args)
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	r := &relay{conns: map[net.Conn]struct{}{}, stats: map[*connStat]struct{}{}}
	go r.control()
	if *inbound != "" {
		for _, pair := range strings.Split(*inbound, ",") {
			port, local, ok := strings.Cut(pair, "=")
			if !ok {
				return fmt.Errorf("bad inbound %q", pair)
			}
			ln, err := net.Listen("tcp", ":"+port)
			if err != nil {
				return err
			}
			go r.serveIn(ln, "127.0.0.1:"+local)
		}
	}
	for _, pair := range strings.Split(*routes, ",") {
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
			n := r.closeAll()
			// A copy wakes up holding, as its point was taken. Its counts are
			// kept (closeAll saved them), so let traffic go at once: the
			// copy's machines should find each other without waiting for us.
			r.hmu.Lock()
			if r.held {
				r.held = false
				r.gate.Unlock()
			}
			r.hmu.Unlock()
			log.Printf("%s changed from %s to %s: closed %d connections", *iface, last, now, n)
			os.WriteFile("/relay.generation", []byte(now+"\n"), 0o644)
			last = now
		}
	}
	return nil
}

type relay struct {
	mu    sync.Mutex
	conns map[net.Conn]struct{}
	stats map[*connStat]struct{}

	// gate is write-locked while the relay holds: no byte is passed on, so
	// the counts below are exactly what each machine has sent and received
	// through the relay, and stay so in a point taken while it holds.
	gate  sync.RWMutex
	hmu   sync.Mutex
	held  bool
	dead  []*connStat
	fault atomic.Int32
	delay atomic.Int64 // added before every write, in nanoseconds
	atCut []statView   // the counts kept when a copy's relay dropped its connections while holding
}

// connStat counts one relayed connection. Key is the TCP connection between
// machines as "from>to", the same on both ends: the dialing side's local
// address and the listening side's.
type connStat struct {
	key, dir   string // dir: out (this side dialed) or in (it was dialed)
	sent, recv atomic.Int64
	a, b       net.Conn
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
			s.a.Close()
			s.b.Close()
			n++
		}
	}
	return n
}

func loopbackKey(k string) bool { return strings.HasPrefix(k, "127.") }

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
			case cmd == "clear":
				r.fault.Store(faultNone)
				r.delay.Store(0)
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
			st := relayState{Held: r.held}
			if r.atCut != nil {
				st.AtCut, st.Conns = true, r.atCut
			}
			r.hmu.Unlock()
			if !st.AtCut {
				st.Conns = r.views()
			}
			json.NewEncoder(c).Encode(st)
		}()
	}
}

const relaySock = "/scry-relay.sock"

// relayctlCmd sends one command to the machine's relay and prints its state.
func relayctlCmd(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: relayctl hold|release|count|isolate|deafen|delay=D|clear")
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

func (r *relay) track(c net.Conn) {
	r.mu.Lock()
	r.conns[c] = struct{}{}
	r.mu.Unlock()
}

func (r *relay) forget(c net.Conn) {
	r.mu.Lock()
	delete(r.conns, c)
	r.mu.Unlock()
	c.Close()
}

func (r *relay) closeAll() int {
	// Keep the counts of the moment the machine became a copy: they are the
	// point's counts (exactly, when the relay was holding in the point).
	r.hmu.Lock()
	if r.atCut == nil {
		r.atCut = r.views()
	}
	r.hmu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	n := len(r.conns)
	for c := range r.conns {
		c.Close()
		delete(r.conns, c)
	}
	return n
}

func (r *relay) serve(ln net.Listener, target string) {
	for {
		in, err := ln.Accept()
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		go func() {
			if r.fault.Load() == faultIsolate {
				in.Close()
				return
			}
			out, err := net.DialTimeout("tcp", target, 2*time.Second)
			if err != nil {
				in.Close()
				return
			}
			r.join(in, out, &connStat{key: out.LocalAddr().String() + ">" + out.RemoteAddr().String(), dir: "out"}, false)
		}()
	}
}

// serveIn is the listening side: bytes from other machines to a member.
func (r *relay) serveIn(ln net.Listener, target string) {
	for {
		in, err := ln.Accept()
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		go func() {
			if r.refuses("in", in.RemoteAddr()) {
				in.Close()
				return
			}
			out, err := net.DialTimeout("tcp", target, 2*time.Second)
			if err != nil {
				in.Close()
				return
			}
			r.join(in, out, &connStat{key: in.RemoteAddr().String() + ">" + in.LocalAddr().String(), dir: "in"}, true)
		}()
	}
}

// join passes bytes both ways between app (the side of this machine's
// program) and wire, counting each byte as it is written. inbound says
// which of the two came from another machine.
func (r *relay) join(a, b net.Conn, st *connStat, inbound bool) {
	app, wire := a, b
	if inbound {
		app, wire = b, a
	}
	r.track(a)
	r.track(b)
	st.a, st.b = a, b
	r.mu.Lock()
	r.stats[st] = struct{}{}
	r.mu.Unlock()
	done := make(chan struct{}, 2)
	go func() { r.pipe(wire, app, &st.sent); done <- struct{}{} }()
	go func() { r.pipe(app, wire, &st.recv); done <- struct{}{} }()
	<-done
	r.forget(a)
	r.forget(b)
	// While holding, a connection that ends keeps its counts, so the
	// counts stay those of the instant the relay began to hold.
	r.hmu.Lock()
	if r.held {
		r.dead = append(r.dead, st)
	} else {
		r.mu.Lock()
		delete(r.stats, st)
		r.mu.Unlock()
	}
	r.hmu.Unlock()
}

func (r *relay) pipe(dst, src net.Conn, n *atomic.Int64) {
	buf := make([]byte, 32<<10)
	for {
		k, err := src.Read(buf)
		if k > 0 {
			if d := r.delay.Load(); d > 0 {
				time.Sleep(time.Duration(d))
			}
			r.gate.RLock()
			w, werr := dst.Write(buf[:k])
			n.Add(int64(w))
			r.gate.RUnlock()
			if werr != nil {
				return
			}
		}
		if err != nil {
			return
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
