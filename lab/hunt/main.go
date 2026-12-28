// Probes of the platform's data plane, run from the lab. Not part of scry.
// Each probe prints OK or a finding, with what it did.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/plat"
)

var ctx = context.Background()
var net, base string
var n int

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Println("  ERROR:", err)
		os.Exit(1)
	}
	return v
}

func ex(id, script string) string {
	c, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := plat.Exec(c, id, "sh", "-c", script)
	if err != nil {
		return "EXEC-ERROR " + strings.ReplaceAll(err.Error(), "\n", " ")
	}
	return strings.TrimSpace(strings.ReplaceAll(string(out), "\n", " "))
}

var prefix = "lh"

func name(s string) string { n++; return fmt.Sprintf("%s-%s-%d", prefix, s, n) }

func mk(mem string) (string, error) {
	nm := name("m")
	d, err := plat.DiskCopy(ctx, base, nm+"-d")
	if err != nil {
		return "", err
	}
	m, err := plat.MachineCreate(ctx, plat.Spec{Name: nm, Disk: d, CPUs: 1, Memory: mem, Network: net,
		Args: []string{"sh", "-c", "mount -t tmpfs -o size=90% tmpfs /dev/shm; while :; do sleep 3600; done"}})
	return m.ID, err
}

func fork(p plat.Point) (string, error) {
	nm := name("f")
	d, err := plat.DiskCopy(ctx, p.Boot(), nm+"-d")
	if err != nil {
		return "", err
	}
	m, err := plat.MachineCreate(ctx, plat.Spec{Name: nm, Disk: d, Point: p.ID, Network: net})
	return m.ID, err
}

func kill(id string) {
	plat.Run(ctx, "machine", "stop", id, "--force", "--wait")
	plat.Run(ctx, "machine", "remove", id)
}

// fill writes k chunks of 8 MiB of random data to memory and to disk, with sums.
func fill(id string, k int) string {
	return ex(id, fmt.Sprintf(`for i in $(seq 1 %d); do head -c 8388608 /dev/urandom > /dev/shm/c$i; md5sum /dev/shm/c$i > /dev/shm/s$i; done; head -c 16777216 /dev/urandom > /disk.c; md5sum /disk.c > /disk.s; sync; echo filled`, k))
}

const check = `b=0; for f in /dev/shm/s*; do md5sum -c $f >/dev/null 2>&1 || b=$((b+1)); done; md5sum -c /disk.s >/dev/null 2>&1 || b=$((b+100)); echo bad=$b`

func verdict(probe, what, out string) {
	tag := "OK  "
	if !strings.Contains(out, "bad=0") {
		tag = "FIND"
	}
	fmt.Printf("%s %s: %s -> %s\n", tag, probe, what, out)
}

func phase(id string) string {
	m, err := plat.Get(ctx, id)
	if err != nil {
		return "get-error"
	}
	return m.Phase
}

func timed(f func() error) (time.Duration, error) {
	t := time.Now()
	err := f()
	return time.Since(t), err
}

func main() {
	which := os.Args[1:]
	run0 := fmt.Sprintf("%d", time.Now().Unix()%100000)
	n = 0
	prefix = "lh" + run0
	net = must(plat.NetworkCreate(ctx, prefix+"-net"))
	base = must(plat.DiskFromImage(ctx, "docker.io/library/busybox:1.37", prefix+"-base"))
	run := map[string]func(){
		"sibling-hibernate": siblingHibernate, "remove-point": removePoint, "resize": resize,
		"hibernate-cycles": hibernateCycles, "busy-capture": busyCapture, "worker-restart": workerRestart,
		"pool-full": poolFull, "point-gone": pointGone, "instant": instant,
		"race-capture": raceCapture, "clock": clockProbe, "clock-steps": clockSteps, "ends-itself": endsItself, "fork-size": forkSize, "hibernated-capture": hibernatedCapture,
		"capture-new-run": captureNewRun, "speed": speed, "fork-address": forkAddress, "unsynced": unsynced, "capture-during-io": captureDuringIO, "storage-restart": storageRestart,
	}
	for _, w := range which {
		fmt.Printf("== %s\n", w)
		run[w]()
	}
	out, _ := plat.Run(ctx, "machine", "list")
	fmt.Println(string(out))
}

// Capture one machine while its sibling hibernates and wakes, over and over.
func siblingHibernate() {
	a := must(mk("256M"))
	b := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12), fill(b, 12))
	for i := 0; i < 12; i++ {
		var wg sync.WaitGroup
		var p plat.Point
		var perr, herr error
		wg.Add(2)
		go func() { defer wg.Done(); p, perr = plat.Capture(ctx, a, name("p")) }()
		go func() {
			defer wg.Done()
			if _, herr = plat.Do(ctx, "hibernate", b); herr == nil {
				_, herr = plat.Do(ctx, "wake", b)
			}
		}()
		wg.Wait()
		if perr != nil || herr != nil {
			fmt.Printf("FIND sibling-hibernate %d: capture err=%v hibernate err=%v\n", i, perr, herr)
			continue
		}
		f, err := fork(p)
		if err != nil {
			fmt.Println("FIND sibling-hibernate fork:", err)
			continue
		}
		verdict("sibling-hibernate", fmt.Sprintf("round %d fork of a", i), ex(f, check))
		verdict("sibling-hibernate", fmt.Sprintf("round %d b after wake", i), ex(b, check))
		kill(f)
	}
	kill(a)
	kill(b)
}

// Remove a point while forks are being made from it.
func removePoint() {
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12))
	for round := 0; round < 4; round++ {
		p := must(plat.Capture(ctx, a, name("p")))
		var wg sync.WaitGroup
		res := make([]string, 4)
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				f, err := fork(p)
				if err != nil {
					res[i] = "fork refused: " + err.Error()
					return
				}
				res[i] = ex(f, check)
				kill(f)
			}(i)
		}
		time.Sleep(time.Duration(round*150) * time.Millisecond)
		_, rerr := plat.Run(ctx, "point", "remove", p.ID)
		wg.Wait()
		fmt.Printf("  round %d: remove point after %dms: err=%v\n", round, round*150, rerr)
		out, _ := plat.Run(ctx, "machine", "list")
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, "lh-f-") && !strings.Contains(line, "running") {
				id := strings.Fields(line)[0]
				g, _ := plat.Run(ctx, "machine", "get", id, "--json")
				fmt.Printf("FIND remove-point round %d: left behind %s\n  get: %.900s\n", round, line, strings.Join(strings.Fields(string(g)), " "))
				_, serr := plat.Do(ctx, "start", id)
				fmt.Printf("  start it: err=%v phase=%s\n", serr, phase(id))
				kill(id)
			}
		}
		for i, r := range res {
			if strings.HasPrefix(r, "fork refused") {
				fmt.Printf("OK   remove-point round %d fork %d: %s\n", round, i, strings.ReplaceAll(r, "\n", " | "))
			} else {
				verdict("remove-point", fmt.Sprintf("round %d fork %d", round, i), r)
			}
		}
	}
	kill(a)
}

// Shrink a running machine's memory below what it holds, then grow it back.
func resize() {
	a := must(mk("512M"))
	fmt.Println("  fill:", fill(a, 30)) // 240 MiB in memory
	for _, mem := range []string{"384M", "256M", "192M", "512M"} {
		_, err := plat.Run(ctx, "machine", "resize", a, "--memory", mem)
		m, _ := plat.Get(ctx, a)
		fmt.Printf("  resize to %s: err=%v phase=%s memory=%d\n", mem, err, m.Phase, m.Shape.Memory)
		if m.Phase == "running" {
			verdict("resize", "after resize to "+mem, ex(a, check))
		}
	}
	p, err := plat.Capture(ctx, a, name("p"))
	if err == nil {
		f, ferr := fork(p)
		if ferr == nil {
			verdict("resize", "fork after resizes", ex(f, check))
			kill(f)
		} else {
			fmt.Println("FIND resize: fork after resizes:", ferr)
		}
	} else {
		fmt.Println("FIND resize: capture after resizes:", err)
	}
	kill(a)
}

// Hibernate and wake one machine many times, fast.
func hibernateCycles() {
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12))
	var worst time.Duration
	for i := 0; i < 40; i++ {
		d, err := timed(func() error {
			if _, err := plat.Do(ctx, "hibernate", a); err != nil {
				return err
			}
			_, err := plat.Do(ctx, "wake", a)
			return err
		})
		if d > worst {
			worst = d
		}
		if err != nil {
			fmt.Printf("FIND hibernate-cycles %d: %v (phase %s)\n", i, err, phase(a))
			break
		}
		if i%10 == 9 {
			verdict("hibernate-cycles", fmt.Sprintf("after %d cycles (slowest %v)", i+1, worst), ex(a, check))
		}
	}
	kill(a)
}

// Capture while the host's CPUs are saturated, and fork.
func busyCapture() {
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12))
	burn := exec.Command("sh", "-c", "for i in $(seq $(nproc)); do (while :; do :; done) & done; sleep 120; kill 0")
	burn.Start()
	go ex(a, "while :; do head -c 1048576 /dev/urandom > /dev/shm/churn; done") // the guest keeps writing memory
	time.Sleep(2 * time.Second)
	for i := 0; i < 10; i++ {
		d, err := timed(func() error {
			p, err := plat.Capture(ctx, a, name("p"))
			if err != nil {
				return err
			}
			f, err := fork(p)
			if err != nil {
				return err
			}
			verdict("busy-capture", fmt.Sprintf("round %d fork", i), ex(f, check))
			kill(f)
			return nil
		})
		if err != nil {
			fmt.Printf("FIND busy-capture %d: %v\n", i, err)
		} else {
			fmt.Printf("  round %d took %v\n", i, d)
		}
	}
	burn.Process.Kill()
	exec.Command("sh", "-c", "pkill -f 'while :; do :; done'").Run()
	kill(a)
}

// Restart the worker service while a capture, a hibernate and a fork are under way.
func workerRestart() {
	a := must(mk("256M"))
	b := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12), fill(b, 12))
	for i := 0; i < 3; i++ {
		var wg sync.WaitGroup
		var p plat.Point
		var perr, herr error
		wg.Add(2)
		go func() { defer wg.Done(); p, perr = plat.Capture(ctx, a, name("p")) }()
		go func() { defer wg.Done(); _, herr = plat.Do(ctx, "hibernate", b) }()
		time.Sleep(time.Duration(50+i*100) * time.Millisecond)
		out, rerr := exec.Command("sudo", "systemctl", "restart", "virtax-worker").CombinedOutput()
		wg.Wait()
		fmt.Printf("  round %d: restart err=%v %s; capture err=%v; hibernate err=%v\n", i, rerr, strings.TrimSpace(string(out)), perr, herr)
		time.Sleep(5 * time.Second)
		fmt.Printf("  phases after restart: a=%s b=%s\n", phase(a), phase(b))
		if phase(b) == "hibernated" {
			if _, err := plat.Do(ctx, "wake", b); err != nil {
				fmt.Println("FIND worker-restart: wake after restart:", err)
			}
		}
		if phase(a) == "running" {
			verdict("worker-restart", fmt.Sprintf("round %d a", i), ex(a, check))
		} else {
			fmt.Printf("FIND worker-restart round %d: a is %s\n", i, phase(a))
		}
		if phase(b) == "running" {
			verdict("worker-restart", fmt.Sprintf("round %d b", i), ex(b, check))
		} else {
			fmt.Printf("FIND worker-restart round %d: b is %s\n", i, phase(b))
		}
		if perr == nil && p.ID != "" {
			if f, err := fork(p); err == nil {
				verdict("worker-restart", fmt.Sprintf("round %d fork of a", i), ex(f, check))
				kill(f)
			} else {
				fmt.Printf("  round %d: fork of the point taken during the restart: %v\n", i, err)
			}
		}
	}
	kill(a)
	kill(b)
}

// Fill the storage pool with points, see what fails and how, then free it
// and see whether the platform comes back.
func poolFull() {
	a := must(mk("1G"))
	fmt.Println("  fill:", fill(a, 80)) // 640 MiB in memory
	var points []string
	for i := 0; i < 40; i++ {
		ex(a, "head -c 33554432 /dev/urandom > /dev/shm/c1; md5sum /dev/shm/c1 > /dev/shm/s1") // new memory each time
		d, err := timed(func() error {
			p, err := plat.Capture(ctx, a, name("p"))
			if err == nil {
				points = append(points, p.ID)
			}
			return err
		})
		if err != nil {
			fmt.Printf("  capture %d refused after %v: %v\n", i, d, err)
			break
		}
		fmt.Printf("  capture %d took %v\n", i, d)
	}
	st, _ := exec.Command("sh", "-c", "df -h / | tail -1").Output()
	fmt.Println("  host disk:", strings.TrimSpace(string(st)))
	fmt.Printf("  a is %s; check: %s\n", phase(a), ex(a, check))
	// With the pool full: can a machine still be stopped, hibernated, removed?
	b, err := mk("256M")
	fmt.Printf("  new machine with the pool full: err=%v\n", err)
	_, herr := plat.Do(ctx, "hibernate", a)
	fmt.Printf("  hibernate with the pool full: err=%v; phase %s\n", herr, phase(a))
	if phase(a) == "hibernated" {
		_, werr := plat.Do(ctx, "wake", a)
		fmt.Printf("  wake: err=%v; phase %s\n", werr, phase(a))
	}
	_, serr := plat.Run(ctx, "machine", "stop", a, "--force", "--wait")
	fmt.Printf("  stop with the pool full: err=%v; phase %s\n", serr, phase(a))
	// Free the pool.
	for _, p := range points {
		plat.Run(ctx, "point", "remove", p)
	}
	time.Sleep(10 * time.Second)
	fmt.Printf("  after removing %d points: a is %s\n", len(points), phase(a))
	if phase(a) != "stopped" {
		_, serr = plat.Run(ctx, "machine", "stop", a, "--force", "--wait")
		fmt.Printf("  stop again: err=%v; phase %s\n", serr, phase(a))
	}
	c, err := mk("256M")
	if err != nil {
		fmt.Println("FIND pool-full: no new machine after freeing the pool:", err)
	} else {
		fmt.Println("  new machine after freeing:", fill(c, 4), ex(c, check))
		kill(c)
	}
	if b != "" {
		kill(b)
	}
	kill(a)
	out, _ := plat.Run(ctx, "machine", "list")
	fmt.Println(string(out))
}

// A point removed while a machine is being made from it: what is left?
func pointGone() {
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12))
	for round, delay := range []int{0, 50, 100, 150, 200, 250, 300, 400} {
		p := must(plat.Capture(ctx, a, name("p")))
		nm := name("g")
		d := must(plat.DiskCopy(ctx, p.Boot(), nm+"-d"))
		done := make(chan string, 1)
		go func() {
			out, err := plat.Run(ctx, "machine", "create", d, "--name", nm, "--wait", "--point", p.ID, "--net", "eth0="+net, "--json")
			done <- fmt.Sprintf("err=%v out=%s", err, strings.TrimSpace(string(out)))
		}()
		time.Sleep(time.Duration(delay) * time.Millisecond)
		_, rerr := plat.Run(ctx, "point", "remove", p.ID)
		res := <-done
		fmt.Printf("  round %d (%dms): point remove err=%v; create: %.600s\n", round, delay, rerr, strings.ReplaceAll(res, "\n", " "))
		id := machineNamed(nm)
		if id == "" {
			fmt.Printf("OK   point-gone round %d: no machine left behind\n", round)
			continue
		}
		g, _ := plat.Run(ctx, "machine", "get", id, "--json")
		fmt.Printf("  left behind: %s phase=%s\n  get: %.400s\n", id, phase(id), strings.TrimSpace(string(g)))
		_, serr := plat.Do(ctx, "start", id)
		fmt.Printf("  start it: err=%v phase=%s\n", serr, phase(id))
		if phase(id) == "running" {
			verdict("point-gone", fmt.Sprintf("round %d machine made from the removed point", round), ex(id, check))
		} else {
			fmt.Printf("FIND point-gone round %d: point removed while a machine was being made from it; the machine is left %s\n", round, phase(id))
		}
		_, xerr := plat.Run(ctx, "machine", "remove", id)
		fmt.Printf("  remove it: err=%v\n", xerr)
	}
	kill(a)
}

// instant: when is a point's instant, when the capture call returns or when
// the point is ready? A running machine counts in memory; the copy's count
// says which. Also times capture and ready, paused and running.
func instant() {
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 10))
	ex(a, "(i=0; while :; do i=$((i+1)); echo $i > /dev/shm/t; mv /dev/shm/t /dev/shm/count; done) > /dev/null 2>&1 &")
	time.Sleep(time.Second)
	read := func(id string) int64 {
		var v int64
		fmt.Sscan(ex(id, "cat /dev/shm/count"), &v)
		return v
	}
	for round := 0; round < 6; round++ {
		paused := round%2 == 1
		if paused {
			plat.Do(ctx, "pause", a)
		}
		before := read(a)
		t0 := time.Now()
		p, err := plat.CaptureStart(ctx, a, name("p"))
		tc := time.Since(t0)
		if err != nil {
			fmt.Println("  capture:", err)
			continue
		}
		afterCapture := int64(-1)
		if !paused {
			afterCapture = read(a)
		}
		p, err = plat.PointWait(ctx, p.ID)
		tr := time.Since(t0)
		afterReady := int64(-1)
		if !paused {
			afterReady = read(a)
		}
		if paused {
			plat.Do(ctx, "resume", a)
		}
		f, ferr := fork(p)
		inFork := int64(-1)
		if ferr == nil {
			inFork = read(f)
			kill(f)
		}
		where := "?"
		switch {
		case paused:
			where = fmt.Sprintf("paused: fork %d, before %d", inFork, before)
		case inFork <= afterCapture:
			where = "at or before the capture call returned"
		case inFork <= afterReady:
			where = "after the capture call returned, by the time it was ready"
		}
		fmt.Printf("  round %d paused=%v: capture call %dms, ready %dms; count before %d, after capture %d, after ready %d, in fork %d: instant %s\n",
			round, paused, tc.Milliseconds(), tr.Milliseconds(), before, afterCapture, afterReady, inFork, where)
		plat.Run(ctx, "point", "remove", p.ID)
	}
	kill(a)
}

// machineNamed finds a machine by name in the platform's list.
func machineNamed(nm string) string {
	out, err := plat.Run(ctx, "machine", "list", "--json")
	if err != nil {
		return ""
	}
	var v any
	json.Unmarshal(out, &v)
	var found string
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			if t["name"] == nm {
				if id, ok := t["id"].(string); ok {
					found = id
				}
			}
			for _, x := range t {
				walk(x)
			}
		case []any:
			for _, x := range t {
				walk(x)
			}
		}
	}
	walk(v)
	return found
}

// raceCapture starts a capture and, at the same moment, another operation on
// the same machine; whatever each answers, the machine and a fork made from
// the point (if one was made) must hold their data.
func raceCapture() {
	ops := []struct {
		name string
		do   func(id string) error
		undo func(id string)
	}{
		{"resize to 192M", func(id string) error {
			_, err := plat.Run(ctx, "machine", "resize", id, "--memory", "192M")
			return err
		},
			func(id string) { plat.Run(ctx, "machine", "resize", id, "--memory", "256M") }},
		{"hibernate", func(id string) error { _, err := plat.Do(ctx, "hibernate", id); return err },
			func(id string) { plat.Do(ctx, "wake", id) }},
		{"pause", func(id string) error { _, err := plat.Do(ctx, "pause", id); return err },
			func(id string) { plat.Do(ctx, "resume", id) }},
		{"stop", func(id string) error { _, err := plat.Run(ctx, "machine", "stop", id, "--wait"); return err },
			func(id string) { plat.Run(ctx, "machine", "start", id, "--wait") }},
	}
	for _, op := range ops {
		for round := 0; round < 3; round++ {
			a := must(mk("256M"))
			fill(a, 12)
			var wg sync.WaitGroup
			var p plat.Point
			var cerr, oerr error
			wg.Add(2)
			go func() { defer wg.Done(); p, cerr = plat.Capture(ctx, a, name("p")) }()
			go func() {
				defer wg.Done()
				time.Sleep(time.Duration(round) * 150 * time.Millisecond)
				oerr = op.do(a)
			}()
			wg.Wait()
			what := fmt.Sprintf("round %d, capture with %s at +%dms (capture err=%v, %s err=%v, phase %s)", round, op.name, round*150, short(cerr), op.name, short(oerr), phase(a))
			op.undo(a)
			if ph := phase(a); ph != "running" {
				fmt.Printf("FIND race-capture %s: machine is %s afterwards\n", what, ph)
			} else {
				verdict("race-capture", what+": the machine", ex(a, check))
			}
			if cerr == nil {
				if f, err := fork(p); err == nil {
					verdict("race-capture", what+": its fork", ex(f, check))
					kill(f)
				} else {
					fmt.Printf("FIND race-capture %s: the point was made but no fork: %v\n", what, short(err))
				}
				plat.Run(ctx, "point", "remove", p.ID)
			}
			kill(a)
		}
	}
}

func short(err error) string {
	if err == nil {
		return "nil"
	}
	s := strings.ReplaceAll(err.Error(), "\n", " ")
	if len(s) > 160 {
		s = s[:160]
	}
	return s
}

// clockProbe compares the guest's clocks with the host's across a pause, a
// hibernation, and in a fork made a while after its capture. A guest's wall
// clock should agree with the host's to within a second after each; its
// monotonic clock says how much time the guest believes went by.
func clockProbe() {
	a := must(mk("256M"))
	offset := func(id string) (float64, float64) {
		t0 := float64(time.Now().UnixNano()) / 1e9
		out := ex(id, "date +%s.%N; cut -d' ' -f1 /proc/uptime")
		t1 := float64(time.Now().UnixNano()) / 1e9
		var g, up float64
		fmt.Sscan(out, &g, &up)
		return g - (t0+t1)/2, up
	}
	report := func(what string, before, after float64, upB, upA float64, gone time.Duration) {
		tag := "OK  "
		if after > 1 || after < -1 {
			tag = "FIND"
		}
		fmt.Printf("%s clock: %s: wall clock off by %.3fs before, %.3fs after; host time gone %.1fs, guest uptime gone %.1fs\n",
			tag, what, before, after, gone.Seconds(), upA-upB)
	}
	for _, c := range []struct {
		what string
		do   func()
	}{
		{"pause 20s", func() { plat.Do(ctx, "pause", a); time.Sleep(20 * time.Second); plat.Do(ctx, "resume", a) }},
		{"hibernate 20s", func() { plat.Do(ctx, "hibernate", a); time.Sleep(20 * time.Second); plat.Do(ctx, "wake", a) }},
		{"shrink and grow", func() {
			plat.Run(ctx, "machine", "resize", a, "--memory", "128M")
			plat.Run(ctx, "machine", "resize", a, "--memory", "256M")
		}},
	} {
		b, upB := offset(a)
		t := time.Now()
		c.do()
		af, upA := offset(a)
		report(c.what, b, af, upB, upA, time.Since(t))
	}
	b, upB := offset(a)
	t := time.Now()
	p := must(plat.Capture(ctx, a, name("p")))
	time.Sleep(30 * time.Second)
	f := must(fork(p))
	af, upA := offset(f)
	report("fork made 30s after its capture", b, af, upB, upA, time.Since(t))
	time.Sleep(3 * time.Second)
	af2, _ := offset(f)
	fmt.Printf("     clock: the fork 3s later: off by %.3fs\n", af2)
	kill(f)
	kill(a)
}

// forkSize makes machines from a point with other memory sizes than the
// captured machine had: each should be refused, or run with its data whole.
func forkSize() {
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12)) // 96 MiB in memory
	p := must(plat.Capture(ctx, a, name("p")))
	for _, mem := range []string{"128M", "512M", "64M"} {
		nm := name("f")
		d := must(plat.DiskCopy(ctx, p.Boot(), nm+"-d"))
		m, err := plat.MachineCreate(ctx, plat.Spec{Name: nm, Disk: d, Point: p.ID, Network: net, Memory: mem})
		if err != nil {
			fmt.Printf("OK   fork-size: %s from a 256M point: refused: %s\n", mem, short(err))
			if id := machineNamed(nm); id != "" {
				fmt.Printf("FIND fork-size: %s refused but left %s (%s)\n", mem, id, phase(id))
				kill(id)
			}
			continue
		}
		g, _ := plat.Get(ctx, m.ID)
		got := ex(m.ID, "grep MemTotal /proc/meminfo; "+check)
		verdict("fork-size", fmt.Sprintf("%s from a 256M point (platform says %d bytes; guest says %s)", mem, g.Shape.Memory, got), got)
		kill(m.ID)
	}
	kill(a)
}

// hibernatedCapture captures a machine while it is hibernated, forks it,
// and wakes the original: both must hold their data.
func hibernatedCapture() {
	for round := 0; round < 3; round++ {
		a := must(mk("256M"))
		fill(a, 12)
		plat.Do(ctx, "hibernate", a)
		p, err := plat.Capture(ctx, a, name("p"))
		fmt.Printf("  round %d: capture of a hibernated machine: err=%v\n", round, short(err))
		if err == nil {
			if f, ferr := fork(p); ferr == nil {
				verdict("hibernated-capture", fmt.Sprintf("round %d fork", round), ex(f, check))
				kill(f)
			} else {
				fmt.Printf("FIND hibernated-capture round %d: point made, fork refused: %s\n", round, short(ferr))
			}
		}
		plat.Do(ctx, "wake", a)
		verdict("hibernated-capture", fmt.Sprintf("round %d original after wake", round), ex(a, check))
		kill(a)
	}
}

// offsetNTP is the guest's wall clock less the host's, taken as the best of
// five tries: the try that came back fastest bounds the error by half its
// round trip.
func offsetNTP(id string) (off, rtt float64) {
	rtt = 1e9
	for i := 0; i < 5; i++ {
		t0 := float64(time.Now().UnixNano()) / 1e9
		out := ex(id, "date +%s.%N")
		t1 := float64(time.Now().UnixNano()) / 1e9
		var g float64
		if _, err := fmt.Sscan(out, &g); err != nil {
			continue
		}
		if t1-t0 < rtt {
			rtt, off = t1-t0, g-(t0+t1)/2
		}
	}
	return off, rtt
}

// clockSteps watches a guest's wall clock from inside, every millisecond or
// so, through rounds of pause and resume, hibernate and wake, and capture,
// and measures the guest's offset from the host after each. A wall clock
// that steps backwards, or falls further behind with each round, is a find.
func clockSteps() {
	nm := name("m")
	d := must(plat.DiskCopy(ctx, base, nm+"-d"))
	m := must(plat.MachineCreate(ctx, plat.Spec{Name: nm, Disk: d, CPUs: 1, Memory: "256M", Network: net,
		Args: []string{"sh", "-c", "mount -t tmpfs tmpfs /dev/shm; while :; do date +%s%N >> /dev/shm/t; done"}}))
	a := m.ID
	time.Sleep(3 * time.Second)
	fmt.Printf("     clock-steps: sample %s\n", ex(a, "tail -n 2 /dev/shm/t"))
	o0, r0 := offsetNTP(a)
	fmt.Printf("     clock-steps: start: guest %+.3fs from the host (round trip %.3fs)\n", o0, r0)
	rounds := []struct {
		what string
		do   func()
	}{
		{"pause 1s", func() { plat.Do(ctx, "pause", a); time.Sleep(time.Second); plat.Do(ctx, "resume", a) }},
		{"pause 0s", func() { plat.Do(ctx, "pause", a); plat.Do(ctx, "resume", a) }},
		{"hibernate 1s", func() { plat.Do(ctx, "hibernate", a); time.Sleep(time.Second); plat.Do(ctx, "wake", a) }},
		{"capture", func() { plat.Capture(ctx, a, name("p")) }},
	}
	for _, r := range rounds {
		var offs []string
		first, last := 0.0, 0.0
		for i := 0; i < 8; i++ {
			r.do()
			time.Sleep(1500 * time.Millisecond)
			o, rt := offsetNTP(a)
			if i == 0 {
				first = o
			}
			last = o
			offs = append(offs, fmt.Sprintf("%+.3f(%.2f)", o, rt))
		}
		tag := "OK  "
		if last-first < -0.25 || last < -1 || last > 1 {
			tag = "FIND"
		}
		fmt.Printf("%s clock-steps: %s x8: guest offset after each (round trip): %s\n", tag, r.what, strings.Join(offs, " "))
	}
	// Steps backwards and jumps forwards, as the guest saw them.
	out := ex(a, `awk 'NR>1{d=$1-p; if(d<0){n++; if(-d>m)m=-d; s=s" "d/1e6} if(d>50e6){f++} } {p=$1} END{printf "samples=%d backwards=%d largest=%.1fms jumps_over_50ms=%d steps_ms:%s", NR, n, m/1e6, f, substr(s,1,400)}' /dev/shm/t`)
	tag := "OK  "
	if !strings.Contains(out, "backwards=0 ") {
		tag = "FIND"
	}
	fmt.Printf("%s clock-steps: the guest's own samples: %s\n", tag, out)
	fmt.Printf("     clock-steps: kernel: %s\n", ex(a, "dmesg | grep -c 'clock set'; dmesg | grep 'clock' | tail -n 4"))
	kill(a)
}

// endsItself looks for machines that end on their own: a machine whose
// command never ends, in a few ways of using exec that Scry uses (a command
// started in the background, a command whose caller gives up, a fork of a
// machine while an exec runs in it), watched for two and a half minutes.
func endsItself() {
	const wait = "while [ ! -x /start ]; do sleep 0.1; done; exec /start"
	mkw := func() string {
		nm := name("e")
		d := must(plat.DiskCopy(ctx, base, nm+"-d"))
		m := must(plat.MachineCreate(ctx, plat.Spec{Name: nm, Disk: d, CPUs: 1, Memory: "256M", Network: net, Args: []string{"sh", "-c", wait}}))
		os.WriteFile("/tmp/start-e", []byte("#!/bin/sh\nsleep 999999 &\nexec sleep 2147483647\n"), 0o755)
		must(0, plat.WriteFile(ctx, m.ID, "/start", "/tmp/start-e", "755"))
		return m.ID
	}
	giveUp := func(id string, after time.Duration) string {
		c, cancel := context.WithTimeout(ctx, after)
		defer cancel()
		_, err := plat.Exec(c, id, "sleep", "60")
		return fmt.Sprint(err)
	}
	type watched struct{ what, id string }
	var ms []watched
	plain := mkw()
	ms = append(ms, watched{"plain, no exec", plain})
	bg := mkw()
	fmt.Println("  background exec:", ex(bg, "nohup sleep 99999 </dev/null >/x.log 2>&1 & echo started"))
	ms = append(ms, watched{"a command started in the background", bg})
	gu := mkw()
	fmt.Println("  exec whose caller gives up after 3 s:", giveUp(gu, 3*time.Second))
	ms = append(ms, watched{"an exec whose caller gave up", gu})
	src := mkw()
	ex(src, "nohup sleep 99999 </dev/null >/x.log 2>&1 &")
	p := must(plat.Capture(ctx, src, name("p")))
	ms = append(ms, watched{"captured, with a background command", src})
	for i := 0; i < 3; i++ {
		f := must(fork(p))
		ms = append(ms, watched{fmt.Sprintf("fork %d of it", i+1), f})
	}
	f := ms[len(ms)-1].id
	fmt.Println("  in a fork, exec whose caller gives up after 3 s:", giveUp(f, 3*time.Second))
	ms[len(ms)-1].what += ", then an exec whose caller gave up"
	long := mkw()
	go plat.Exec(ctx, long, "sleep", "600")
	time.Sleep(2 * time.Second)
	p2 := must(plat.Capture(ctx, long, name("p")))
	ms = append(ms, watched{"captured while an exec runs", long})
	f2 := must(fork(p2))
	ms = append(ms, watched{"fork of it", f2})
	start := time.Now()
	last := map[string]string{}
	for time.Since(start) < 150*time.Second {
		for _, m := range ms {
			ph := phase(m.id)
			if ph != last[m.id] {
				fmt.Printf("  %5.1fs %-58s %s\n", time.Since(start).Seconds(), m.what, ph)
				last[m.id] = ph
			}
		}
		time.Sleep(3 * time.Second)
	}
	for _, m := range ms {
		tag := "OK  "
		if last[m.id] != "running" {
			tag = "FIND"
		}
		fmt.Printf("%s ends-itself: %s: %s after %.0fs\n", tag, m.what, last[m.id], time.Since(start).Seconds())
		if last[m.id] != "running" {
			g, _ := plat.Run(ctx, "machine", "get", m.id, "--json")
			fmt.Printf("  get: %.700s\n", strings.Join(strings.Fields(string(g)), " "))
		}
	}
	for _, m := range ms {
		kill(m.id)
	}
}

// Capture a fork the moment it is made, before its new run has settled, and
// check what the point holds (0.1.25 changed how such a capture waits).
func captureNewRun() {
	a := must(mk("256M"))
	fill(a, 12)
	p0 := must(plat.Capture(ctx, a, name("p")))
	for _, wait := range []int{0, 20, 100, 400} {
		for round := 0; round < 3; round++ {
			f, err := fork(p0)
			if err != nil {
				fmt.Printf("FIND capture-new-run: fork refused: %s\n", short(err))
				continue
			}
			time.Sleep(time.Duration(wait) * time.Millisecond)
			p, cerr := plat.Capture(ctx, f, name("p"))
			what := fmt.Sprintf("capture %d ms after the fork was made, round %d (err=%s)", wait, round, short(cerr))
			if cerr == nil {
				if g, gerr := fork(p); gerr == nil {
					verdict("capture-new-run", what+": its fork", ex(g, check))
					kill(g)
				} else {
					fmt.Printf("FIND capture-new-run %s: point made, fork refused: %s\n", what, short(gerr))
				}
				plat.Run(ctx, "point", "remove", p.ID)
			}
			if ph := phase(f); ph != "running" {
				fmt.Printf("FIND capture-new-run %s: the fork is %s afterwards\n", what, ph)
			} else {
				verdict("capture-new-run", what+": the fork", ex(f, check))
			}
			kill(f)
		}
	}
	kill(a)
}

// Writes still in the page cache, not yet on disk, when the point is taken:
// a fork holds that memory, so it must read them back whole.
func unsynced() {
	for round := 0; round < 3; round++ {
		a := must(mk("256M"))
		out := ex(a, `head -c 33554432 /dev/urandom > /u.bin; md5sum /u.bin > /dev/shm/u.sum; echo written`)
		p, err := plat.Capture(ctx, a, name("p"))
		what := fmt.Sprintf("round %d, 32 MiB written without sync (%s), capture err=%s", round, out, short(err))
		if err == nil {
			if f, ferr := fork(p); ferr == nil {
				verdict("unsynced", what+": its fork", ex(f, `md5sum -c /dev/shm/u.sum >/dev/null 2>&1 && echo bad=0 || echo bad=1`))
				kill(f)
			} else {
				fmt.Printf("FIND unsynced %s: fork refused: %s\n", what, short(ferr))
			}
			plat.Run(ctx, "point", "remove", p.ID)
		}
		verdict("unsynced", what+": the original", ex(a, `md5sum -c /dev/shm/u.sum >/dev/null 2>&1 && echo bad=0 || echo bad=1`))
		kill(a)
	}
}

// A writer appends numbered, synced records the whole time; the point is
// taken in the middle. Each fork's file must be whole records 1..k in order,
// and k must be at least what the writer had seen synced before the capture.
func captureDuringIO() {
	writer := `i=0; while :; do i=$((i+1)); printf '%08d %s\n' $i 0123456789abcdef0123456789abcdef0123456789abcdef >> /log; sync /log 2>/dev/null || sync; echo $i > /dev/shm/synced; done`
	checkLog := `n=$(wc -l < /log); bad=$(awk '{ if ($1+0 != NR || length($0) != 57) b++ } END { print b+0 }' /log); echo lines=$n bad=$bad`
	for round := 0; round < 3; round++ {
		a := must(mk("256M"))
		ex(a, "("+writer+") > /dev/null 2>&1 &")
		time.Sleep(3 * time.Second)
		before := ex(a, `cat /dev/shm/synced`)
		p, err := plat.Capture(ctx, a, name("p"))
		what := fmt.Sprintf("round %d, synced up to %s before the capture, capture err=%s", round, before, short(err))
		if err == nil {
			for k := 0; k < 3; k++ {
				f, ferr := fork(p)
				if ferr != nil {
					fmt.Printf("FIND capture-during-io %s: fork refused: %s\n", what, short(ferr))
					continue
				}
				got := ex(f, `pkill -STOP -f "[s]ynced" 2>/dev/null; `+checkLog)
				fmt.Printf("  %s, fork %d: %s\n", what, k, got)
				if !strings.Contains(got, "bad=0") {
					fmt.Printf("FIND capture-during-io %s, fork %d: torn or missing records: %s\n", what, k, got)
				}
				var lines, want int
				fmt.Sscanf(strings.TrimPrefix(got, "lines="), "%d", &lines)
				fmt.Sscanf(strings.TrimSpace(before), "%d", &want)
				if want > 0 && lines < want {
					fmt.Printf("FIND capture-during-io %s, fork %d: %d records, fewer than the %d synced before the capture\n", what, k, lines, want)
				}
				kill(f)
			}
			plat.Run(ctx, "point", "remove", p.ID)
		}
		kill(a)
	}
}

// Restart the storage service while a point is being taken and while forks
// are being made from one: what is left must be whole, or refused.
func storageRestart() {
	svc := strings.Replace("PLATFORM-storage", "PLATFORM", os.Getenv("PLATFORM_NAME"), 1)
	if os.Getenv("PLATFORM_NAME") == "" {
		fmt.Println("  set PLATFORM_NAME to the platform's name; skipped")
		return
	}
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12))
	for i := 0; i < 3; i++ {
		p0, err := plat.CaptureStart(ctx, a, name("p"))
		time.Sleep(time.Duration(i*150) * time.Millisecond)
		out, rerr := exec.Command("sudo", "systemctl", "restart", svc).CombinedOutput()
		fmt.Printf("  round %d: capture start err=%s; restart err=%v %s\n", i, short(err), rerr, strings.TrimSpace(string(out)))
		if err != nil {
			continue
		}
		p, werr := plat.PointWait(ctx, p0.ID)
		fmt.Printf("  round %d: point wait err=%s\n", i, short(werr))
		if ph := phase(a); ph != "running" {
			fmt.Printf("FIND storage-restart round %d: the machine is %s afterwards\n", i, ph)
		} else {
			verdict("storage-restart", fmt.Sprintf("round %d the machine", i), ex(a, check))
		}
		if werr == nil {
			var wg sync.WaitGroup
			ids := make([]string, 3)
			errs := make([]error, 3)
			for k := range ids {
				wg.Add(1)
				go func(k int) { defer wg.Done(); ids[k], errs[k] = fork(p) }(k)
			}
			time.Sleep(200 * time.Millisecond)
			exec.Command("sudo", "systemctl", "restart", svc).Run()
			wg.Wait()
			for k := range ids {
				what := fmt.Sprintf("round %d fork %d made across a restart (err=%s)", i, k, short(errs[k]))
				if errs[k] != nil {
					fmt.Println("  " + what)
					continue
				}
				time.Sleep(time.Second)
				if ph := phase(ids[k]); ph != "running" {
					fmt.Printf("FIND storage-restart %s: it is %s\n", what, ph)
				} else {
					verdict("storage-restart", what, ex(ids[k], check))
				}
				kill(ids[k])
			}
			plat.Run(ctx, "point", "remove", p.ID)
		}
		time.Sleep(3 * time.Second)
	}
	kill(a)
}

// How long the platform takes: to boot a machine from its disk, to capture a
// running one, and to start a fork from the point, each until the machine
// answers. Medians of several rounds, to compare releases on one host.
func speed() {
	med := func(d []time.Duration) time.Duration {
		if len(d) == 0 {
			return -1
		}
		s := append([]time.Duration(nil), d...)
		for i := range s {
			for j := i + 1; j < len(s); j++ {
				if s[j] < s[i] {
					s[i], s[j] = s[j], s[i]
				}
			}
		}
		return s[len(s)/2].Round(time.Millisecond)
	}
	answer := func(id string) time.Duration {
		t := time.Now()
		for time.Since(t) < 60*time.Second {
			if strings.TrimSpace(ex(id, "echo ok")) == "ok" {
				return time.Since(t)
			}
			time.Sleep(20 * time.Millisecond)
		}
		return -1
	}
	var boot, bootAns, capCall, capReady, forkMade, forkAns []time.Duration
	for i := 0; i < 5; i++ {
		t := time.Now()
		id, err := mk("256M")
		if err != nil {
			fmt.Println("  boot:", short(err))
			continue
		}
		boot = append(boot, time.Since(t))
		bootAns = append(bootAns, answer(id))
		kill(id)
	}
	a := must(mk("256M"))
	fmt.Println("  fill:", fill(a, 12))
	for i := 0; i < 10; i++ {
		t := time.Now()
		p0, err := plat.CaptureStart(ctx, a, name("p"))
		if err != nil {
			fmt.Println("  capture:", short(err))
			continue
		}
		capCall = append(capCall, time.Since(t))
		p, err := plat.PointWait(ctx, p0.ID)
		if err != nil {
			fmt.Println("  point wait:", short(err))
			continue
		}
		capReady = append(capReady, time.Since(t))
		t = time.Now()
		f, err := fork(p)
		if err != nil {
			fmt.Println("  fork:", short(err))
			plat.Run(ctx, "point", "remove", p.ID)
			continue
		}
		forkMade = append(forkMade, time.Since(t))
		forkAns = append(forkAns, answer(f))
		if i == 0 {
			verdict("speed", "first fork", ex(f, check))
		}
		kill(f)
		plat.Run(ctx, "point", "remove", p.ID)
	}
	kill(a)
	ver, _ := plat.Run(ctx, "version")
	fmt.Printf("SPEED %s| boot %v, answers %v later | capture call %v, ready %v | fork made %v, answers %v later | rounds %d %d\n",
		strings.SplitN(string(ver), ",", 2)[0]+" ", med(boot), med(bootAns), med(capCall), med(capReady), med(forkMade), med(forkAns), len(boot), len(capReady))
}

// A fork carries on with its parent's memory, network setup included. On the
// parent's own network, while the parent still runs, who answers at the
// parent's address: the parent, or its copy? And does the copy's network
// setup follow the address the platform gives it?
func forkAddress() {
	serve := `(while :; do cat /dev/shm/id | nc -l -p 9000; done) > /dev/null 2>&1 &`
	addrOf := func(id string) string {
		m, err := plat.Get(ctx, id)
		if err != nil {
			return ""
		}
		return m.Address("eth0")
	}
	ask := func(from, addr string) string {
		return ex(from, fmt.Sprintf("nc -w 2 %s 9000 < /dev/null 2>&1 | head -1", strings.Split(addr, "/")[0]))
	}
	for round := 0; round < 3; round++ {
		a := must(mk("256M"))
		b := must(mk("256M"))
		ex(a, "echo a-orig > /dev/shm/id; "+serve)
		time.Sleep(time.Second)
		aAddr, bAddr := addrOf(a), addrOf(b)
		fmt.Printf("  round %d: a at %s (inside: %s), b at %s; b asks a: %s\n", round, aAddr, ex(a, "ip -4 -o addr show eth0 | awk '{print $4}'"), bAddr, ask(b, aAddr))
		p, err := plat.Capture(ctx, a, name("p"))
		if err != nil {
			fmt.Println("  capture:", short(err))
			kill(a)
			kill(b)
			continue
		}
		c, err := fork(p)
		if err != nil {
			fmt.Println("  fork:", short(err))
		} else {
			ex(c, "echo a-copy > /dev/shm/id")
			cAddr := addrOf(c)
			inside := ex(c, "ip -4 -o addr show eth0 | awk '{print $4}'")
			fmt.Printf("  round %d: the copy, on the same network, is given %s; inside it has %s\n", round, cAddr, inside)
			if cAddr != "" && !strings.Contains(inside, strings.Split(cAddr, "/")[0]) {
				fmt.Printf("FIND fork-address round %d: the copy was given %s but its own setup says %s\n", round, cAddr, inside)
			}
			hijack := 0
			var seen []string
			for i := 0; i < 6; i++ {
				got := ask(b, aAddr)
				seen = append(seen, got)
				if strings.Contains(got, "a-copy") {
					hijack++
				}
				time.Sleep(300 * time.Millisecond)
			}
			fmt.Printf("  round %d: b asks the parent's address 6 times: %s\n", round, strings.Join(seen, " "))
			if hijack > 0 {
				fmt.Printf("FIND fork-address round %d: the copy answered at its parent's address %d of 6 times, while the parent still ran\n", round, hijack)
			} else {
				fmt.Printf("OK   fork-address round %d: only the parent answered at its own address (bad=0)\n", round)
			}
			fmt.Printf("  round %d: b asks the copy's address: %s; the copy asks b: %s\n", round, ask(b, cAddr), ex(c, "ping -c1 -W2 "+strings.Split(bAddr, "/")[0]+" >/dev/null 2>&1 && echo reaches-b || echo no-route"))
			kill(c)
		}
		plat.Run(ctx, "point", "remove", p.ID)
		kill(a)
		kill(b)
	}
}
