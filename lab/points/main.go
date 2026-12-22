// Probes of the platform's points, run from the lab. Not part of scry.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/plat"
)

var ctx = context.Background()

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Println("ERROR:", err)
		os.Exit(1)
	}
	return v
}

func ex(id, script string) string {
	out, err := plat.Exec(ctx, id, "sh", "-c", script)
	if err != nil {
		return "EXEC-ERROR " + err.Error()
	}
	return strings.TrimSpace(string(out))
}

var net string

func mk(name, disk, point string) string {
	s := plat.Spec{Name: name, Disk: disk, Point: point, Network: net}
	if point == "" {
		s.CPUs, s.Memory, s.Args = 1, "256M", []string{"sh", "-c", "mount -t tmpfs tmpfs /dev/shm 2>/dev/null; while :; do sleep 3600; done"}
	}
	m := must(plat.MachineCreate(ctx, s))
	return m.ID
}

func fork(p plat.Point, name string) string {
	d := must(plat.DiskCopy(ctx, p.Boot(), name+"-d"))
	return mk(name, d, p.ID)
}

const checkAll = `for f in /dev/shm/s*; do md5sum -c $f >/dev/null 2>&1 || echo BAD $f; done; ls /dev/shm/s* | wc -l`

func main() {
	defer func() { out, _ := plat.Run(ctx, "machine", "list"); fmt.Println(string(out)) }()
	net = must(plat.NetworkCreate(ctx, "lp-net"))
	base := must(plat.DiskFromImage(ctx, "docker.io/library/busybox:1.37", "lp-base"))
	m := mk("lp-g0", must(plat.DiskCopy(ctx, base, "lp-d0")), "")
	fmt.Println("g0:", ex(m, "head -c 33554432 /dev/urandom > /dev/shm/c0; md5sum /dev/shm/c0 > /dev/shm/s0; echo ok"))
	bad := 0
	for g := 1; g <= 12; g++ {
		t0 := time.Now()
		p := must(plat.Capture(ctx, m, fmt.Sprintf("lp-p%d", g)))
		t1 := time.Now()
		n := fork(p, fmt.Sprintf("lp-g%d", g))
		t2 := time.Now()
		plat.Run(ctx, "machine", "stop", m, "--force", "--wait")
		plat.Run(ctx, "machine", "remove", m)
		m = n
		h := "-"
		if g%3 == 0 {
			plat.Do(ctx, "hibernate", m)
			plat.Do(ctx, "wake", m)
			h = "hibernated"
		}
		out := ex(m, checkAll+fmt.Sprintf("; head -c 8388608 /dev/urandom > /dev/shm/c%d; md5sum /dev/shm/c%d > /dev/shm/s%d", g, g, g))
		if strings.Contains(out, "BAD") || strings.Contains(out, "ERROR") {
			bad++
		}
		fmt.Printf("gen %2d capture %5dms fork %5dms %-10s -> %s\n", g, t1.Sub(t0).Milliseconds(), t2.Sub(t1).Milliseconds(), h, strings.ReplaceAll(out, "\n", " "))
	}
	fmt.Println("chain: generations with a bad checksum:", bad)

	p := must(plat.Capture(ctx, m, "lp-ps"))
	var wg sync.WaitGroup
	for s := 1; s <= 6; s++ {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			n := fork(p, fmt.Sprintf("lp-s%d", s))
			fmt.Printf("sibling %d -> %s\n", s, strings.ReplaceAll(ex(n, checkAll), "\n", " "))
		}(s)
	}
	wg.Wait()

	// Race: pause, ask for a capture without waiting, resume at once, write a
	// marker to the disk. A point that holds the marker was taken after the
	// resume.
	r := mk("lp-race", must(plat.DiskCopy(ctx, base, "lp-dr")), "")
	late, tries := 0, 40
	for i := 1; i <= tries; i++ {
		ex(r, "rm -f /after; sync")
		plat.Do(ctx, "pause", r)
		p := must(plat.CaptureStart(ctx, r, fmt.Sprintf("lp-r%d", i)))
		plat.Do(ctx, "resume", r)
		ex(r, fmt.Sprintf("echo %d > /after; sync", i))
		p = must(plat.PointWait(ctx, p.ID))
		f := fork(p, fmt.Sprintf("lp-rf%d", i))
		if out := ex(f, "test -e /after && echo late || echo early"); out == "late" {
			late++
			fmt.Println("race", i, ": the point holds the write made after the resume")
		} else if out != "early" {
			fmt.Println("race", i, ":", out)
		}
		plat.Run(ctx, "machine", "stop", f, "--force", "--wait")
		plat.Run(ctx, "machine", "remove", f)
	}
	fmt.Printf("race: %d of %d points were taken after the resume\n", late, tries)
}
