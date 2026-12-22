// Narrow down memory that comes back wrong after a capture. Not part of scry.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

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

func mk(name, mem string) string {
	m := must(plat.MachineCreate(ctx, plat.Spec{Name: name, Disk: must(plat.DiskCopy(ctx, base, name+"-d")), CPUs: 1, Memory: mem,
		Network: net, Args: []string{"sh", "-c", "mount -t tmpfs -o size=95% tmpfs /dev/shm; while :; do sleep 3600; done"}}))
	return m.ID
}

func fork(p plat.Point, name string) string {
	return must(plat.MachineCreate(ctx, plat.Spec{Name: name, Disk: must(plat.DiskCopy(ctx, p.Boot(), name+"-d")), Point: p.ID, Network: net})).ID
}

// check lists chunks whose sum is wrong; for each, whether it is all zeros.
const check = `bad=0; for f in /dev/shm/s*; do if ! md5sum -c $f >/dev/null 2>&1; then c=${f#/dev/shm/s}; z=$(head -c 8388608 /dev/zero | cmp -s - /dev/shm/c$c && echo zero || echo other); echo -n "c$c:$z "; bad=$((bad+1)); fi; done; echo "bad=$bad of $(ls /dev/shm/s* | wc -l)"`

func fill(id string, n int) string {
	return ex(id, fmt.Sprintf(`for i in $(seq 1 %d); do head -c 8388608 /dev/urandom > /dev/shm/c$i || break; md5sum /dev/shm/c$i > /dev/shm/s$i; done; free -m | sed -n 2p; df -m /dev/shm | tail -1`, n))
}

func main() {
	net = must(plat.NetworkCreate(ctx, "lm-net"))
	base = must(plat.DiskFromImage(ctx, "docker.io/library/busybox:1.37", "lm-base"))
	for _, c := range []struct {
		mem string
		n   int
	}{{"256M", 10}, {"256M", 14}, {"256M", 20}, {"512M", 20}, {"512M", 40}, {"1G", 80}} {
		tag := fmt.Sprintf("%s-%d", strings.ToLower(c.mem), c.n)
		m := mk("lm-"+tag, c.mem)
		fmt.Printf("== %s x %d chunks of 8 MiB: %s\n", c.mem, c.n, fill(m, c.n))
		fmt.Println("   origin before:", ex(m, check))
		p := must(plat.Capture(ctx, m, "lm-p-"+tag))
		fmt.Println("   origin after capture:", ex(m, check))
		f := fork(p, "lm-f-"+tag)
		fmt.Println("   fork:", ex(f, check))
		p2 := must(plat.Capture(ctx, f, "lm-p2-"+tag))
		f2 := fork(p2, "lm-f2-"+tag)
		fmt.Println("   fork of fork:", ex(f2, check))
		plat.Do(ctx, "hibernate", m)
		plat.Do(ctx, "wake", m)
		fmt.Println("   origin after hibernate:", ex(m, check))
		for _, id := range []string{m, f, f2} {
			plat.Run(ctx, "machine", "stop", id, "--force", "--wait")
			plat.Run(ctx, "machine", "remove", id)
		}
	}
	out, _ := plat.Run(ctx, "machine", "list")
	fmt.Println(string(out))
}
