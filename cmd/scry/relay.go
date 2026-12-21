package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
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
	fs.Parse(args)
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	r := &relay{conns: map[net.Conn]struct{}{}}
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
			out, err := net.DialTimeout("tcp", target, 2*time.Second)
			if err != nil {
				in.Close()
				return
			}
			r.track(in)
			r.track(out)
			done := make(chan struct{}, 2)
			pipe := func(dst, src net.Conn) {
				io.Copy(dst, src)
				done <- struct{}{}
			}
			go pipe(out, in)
			go pipe(in, out)
			<-done
			r.forget(in)
			r.forget(out)
		}()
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
