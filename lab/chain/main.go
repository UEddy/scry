// Which memory comes back wrong down a chain of forks. Not part of scry.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/UEddy/scry/internal/plat"
)

var ctx = context.Background()
var net, base string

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
	return strings.TrimSpace(strings.ReplaceAll(string(out), "\n", " "))
}

const check = `bad=""; for f in /dev/shm/s*; do if ! md5sum -c $f >/dev/null 2>&1; then c=${f#/dev/shm/s}; z=$(head -c 4194304 /dev/zero | cmp -s - /dev/shm/c$c && echo z || echo x); bad="$bad c$c$z"; fi; done; echo "bad:${bad:- none}"`

func write(id string, g int) string {
	return ex(id, fmt.Sprintf(`head -c 4194304 /dev/urandom > /dev/shm/c%d; md5sum /dev/shm/c%d > /dev/shm/s%d; echo ok`, g, g, g))
}

func run(variant string, depth int, removeParent, hib bool) {
	fmt.Printf("== %s\n", variant)
	m := must(plat.MachineCreate(ctx, plat.Spec{Name: "lc-" + variant + "-0", Disk: must(plat.DiskCopy(ctx, base, "lc-"+variant+"-d0")), CPUs: 1, Memory: "256M",
		Network: net, Args: []string{"sh", "-c", "mount -t tmpfs tmpfs /dev/shm; while :; do sleep 3600; done"}})).ID
	write(m, 0)
	var keep []string
	first := -1
	for g := 1; g <= depth; g++ {
		t := time.Now()
		p := must(plat.Capture(ctx, m, fmt.Sprintf("lc-%s-p%d", variant, g)))
		n := must(plat.MachineCreate(ctx, plat.Spec{Name: fmt.Sprintf("lc-%s-%d", variant, g), Disk: must(plat.DiskCopy(ctx, p.Boot(), fmt.Sprintf("lc-%s-d%d", variant, g))), Point: p.ID, Network: net})).ID
		ms := time.Since(t).Milliseconds()
		if removeParent {
			plat.Run(ctx, "machine", "stop", m, "--force", "--wait")
			plat.Run(ctx, "machine", "remove", m)
		} else {
			keep = append(keep, m)
		}
		m = n
		h := ""
		if hib && g%3 == 0 {
			plat.Do(ctx, "hibernate", m)
			plat.Do(ctx, "wake", m)
			h = " hib"
		}
		r := ex(m, check)
		if first < 0 && r != "bad: none" {
			first = g
		}
		write(m, g)
		fmt.Printf("  gen %2d (%4dms%s): %s\n", g, ms, h, r)
	}
	if !removeParent && len(keep) > 0 {
		fmt.Println("  first parent now:", ex(keep[0], check))
	}
	fmt.Printf("  first bad generation: %d\n", first)
	for _, id := range append(keep, m) {
		plat.Run(ctx, "machine", "stop", id, "--force", "--wait")
		plat.Run(ctx, "machine", "remove", id)
	}
}

func main() {
	net = must(plat.NetworkCreate(ctx, "lc-net"))
	base = must(plat.DiskFromImage(ctx, "docker.io/library/busybox:1.37", "lc-base"))
	run("keep", 18, false, false)
	run("remove", 18, true, false)
	run("removehib", 18, true, true)
	run("keephib", 18, false, true)
	out, _ := plat.Run(ctx, "point", "list")
	fmt.Println("points:", strings.Count(string(out), "\n"))
}
