// Is a fork's memory from one instant? A program in the machine writes a round
// number into every page in turn and checks the page held the round before.
// Each copy below runs on and reports pages that were not. Not part of scry.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/UEddy/scry/internal/plat"
)

var ctx = context.Background()
var net, base, guest, prefix string
var n int
var finds int

func name(s string) string { n++; return fmt.Sprintf("%s-%s-%d", prefix, s, n) }

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Println("ERROR:", err)
		os.Exit(1)
	}
	return v
}

func kill(id string) {
	plat.Run(ctx, "machine", "stop", id, "--force", "--wait")
	plat.Run(ctx, "machine", "remove", id)
}

func origin() string {
	nm := name("o")
	m := must(plat.MachineCreate(ctx, plat.Spec{Name: nm, Disk: must(plat.DiskCopy(ctx, base, nm+"-d")), CPUs: 2, Memory: "512M", Network: net,
		Args: []string{"sh", "-c", "while [ ! -x /tear ]; do sleep 0.2; done; exec /tear 96 2"}}))
	if err := plat.WriteFile(ctx, m.ID, "/tear", guest, "0755"); err != nil {
		fmt.Println("ERROR write:", err)
		os.Exit(1)
	}
	time.Sleep(3 * time.Second)
	return m.ID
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

func status(id string) string {
	b, err := plat.ReadFile(ctx, id, "/tear.status")
	if err != nil {
		return "READ-ERROR " + err.Error()
	}
	return strings.TrimSpace(string(b))
}

// look lets a machine run for a while, then says whether any page was wrong and
// whether the program still runs.
func look(id, what string, wait time.Duration) bool {
	time.Sleep(wait)
	a := status(id)
	time.Sleep(2 * time.Second)
	b := status(id)
	alive := a != b && !strings.HasPrefix(b, "READ")
	bad := !strings.Contains(b, " bad=0 ")
	tag := "ok"
	if bad || !alive {
		tag = "FIND"
		finds++
	}
	fmt.Printf("%s %s: alive=%v %s\n", tag, what, alive, after(b))
	if bad {
		l, _ := plat.ReadFile(ctx, id, "/tear.log")
		fmt.Printf("   log: %s\n", strings.ReplaceAll(strings.TrimSpace(string(l)), "\n", "\n   log: "))
	}
	return !bad && alive
}

func after(s string) string {
	if i := strings.Index(s, " "); i > 0 {
		return s[i+1:]
	}
	return s
}

func capture(id string) (plat.Point, error) { return plat.Capture(ctx, id, name("p")) }

func forkLook(p plat.Point, what string) {
	f, err := fork(p)
	if err != nil {
		fmt.Printf("FIND %s: fork failed: %v\n", what, err)
		finds++
		return
	}
	look(f, what, 8*time.Second)
	kill(f)
}

func main() {
	prefix = fmt.Sprintf("lt%d", time.Now().Unix()%100000)
	guest = os.Args[1]
	which := os.Args[2:]
	net = must(plat.NetworkCreate(ctx, prefix+"-net"))
	base = must(plat.DiskFromImage(ctx, "docker.io/library/busybox:1.37", prefix+"-base"))
	run := map[string]func(){
		"control": func() {
			o := origin()
			look(o, "control origin, 25 s", 25*time.Second)
			kill(o)
		},
		"capture": func() {
			o := origin()
			for i := 0; i < 8; i++ {
				p, err := capture(o)
				if err != nil {
					fmt.Printf("FIND capture %d: %v\n", i, err)
					finds++
					continue
				}
				forkLook(p, fmt.Sprintf("capture %d fork", i))
			}
			look(o, "capture origin after 8", 0)
			kill(o)
		},
		"paused": func() {
			o := origin()
			for i := 0; i < 5; i++ {
				plat.Do(ctx, "pause", o)
				p, err := capture(o)
				plat.Do(ctx, "resume", o)
				if err != nil {
					fmt.Printf("FIND paused %d: %v\n", i, err)
					finds++
					continue
				}
				forkLook(p, fmt.Sprintf("paused capture %d fork", i))
			}
			look(o, "paused origin after 5", 0)
			kill(o)
		},
		"started": func() { // the capture is only asked for; the machine is busy at once
			o := origin()
			for i := 0; i < 5; i++ {
				p, err := plat.CaptureStart(ctx, o, name("p"))
				if err == nil {
					p, err = plat.PointWait(ctx, p.ID)
				}
				if err != nil {
					fmt.Printf("FIND started %d: %v\n", i, err)
					finds++
					continue
				}
				forkLook(p, fmt.Sprintf("started capture %d fork", i))
			}
			kill(o)
		},
		"chain": func() {
			o := origin()
			id := o
			var made []string
			for d := 1; d <= 5; d++ {
				p, err := capture(id)
				if err != nil {
					fmt.Printf("FIND chain depth %d: %v\n", d, err)
					finds++
					break
				}
				f, err := fork(p)
				if err != nil {
					fmt.Printf("FIND chain depth %d fork: %v\n", d, err)
					finds++
					break
				}
				look(f, fmt.Sprintf("chain depth %d", d), 6*time.Second)
				made = append(made, f)
				id = f
			}
			for i, f := range made {
				look(f, fmt.Sprintf("chain depth %d again", i+1), 0)
				kill(f)
			}
			kill(o)
		},
		"early": func() { // capture a fork while it may still be fetching its memory
			o := origin()
			p := must(capture(o))
			for i := 0; i < 5; i++ {
				f, err := fork(p)
				if err != nil {
					fmt.Printf("FIND early %d fork: %v\n", i, err)
					finds++
					continue
				}
				q, err := capture(f)
				if err != nil {
					fmt.Printf("FIND early %d capture: %v\n", i, err)
					finds++
				} else {
					forkLook(q, fmt.Sprintf("early %d grandchild", i))
				}
				look(f, fmt.Sprintf("early %d child", i), 2*time.Second)
				kill(f)
			}
			kill(o)
		},
		"hibernate": func() {
			o := origin()
			for i := 0; i < 5; i++ {
				if _, err := plat.Do(ctx, "hibernate", o); err != nil {
					fmt.Printf("FIND hibernate %d: %v\n", i, err)
					finds++
					continue
				}
				plat.Do(ctx, "wake", o)
				look(o, fmt.Sprintf("hibernate %d woken", i), 4*time.Second)
			}
			kill(o)
		},
		"busy-host": func() {
			o := origin()
			burn := exec.Command("sh", "-c", "for i in $(seq $(nproc)); do (while :; do :; done) & done; sleep 300; kill 0")
			burn.Start()
			for i := 0; i < 5; i++ {
				p, err := capture(o)
				if err != nil {
					fmt.Printf("FIND busy-host %d: %v\n", i, err)
					finds++
					continue
				}
				forkLook(p, fmt.Sprintf("busy host capture %d fork", i))
			}
			burn.Process.Kill()
			exec.Command("sh", "-c", "pkill -f 'while :; do :; done'").Run()
			look(o, "busy host origin", 0)
			kill(o)
		},
		"siblings": func() { // many forks of one point at once
			o := origin()
			p := must(capture(o))
			var fs []string
			for i := 0; i < 6; i++ {
				f, err := fork(p)
				if err != nil {
					fmt.Printf("FIND siblings %d: %v\n", i, err)
					finds++
					continue
				}
				fs = append(fs, f)
			}
			time.Sleep(5 * time.Second)
			for i, f := range fs {
				look(f, fmt.Sprintf("sibling %d", i), 0)
				kill(f)
			}
			kill(o)
		},
	}
	for _, w := range which {
		fmt.Printf("== %s\n", w)
		t := time.Now()
		run[w]()
		fmt.Printf("   (%s took %v)\n", w, time.Since(t).Round(time.Second))
	}
	fmt.Printf("finds=%d\n", finds)
	out, _ := plat.Run(ctx, "machine", "list")
	fmt.Println(string(out))
}
