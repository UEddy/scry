// Package fault breaks a running cluster on a schedule: through the
// platform itself (pause, power cut, hibernate, shrinking memory), through
// the relay on a member (cut off, one-way, slow network), and inside the
// member (clock jump, full disk).
package fault

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/plat"
)

// Kinds of fault.
const (
	None      = "none"      // a control copy: nothing is done to it
	Pause     = "pause"     // pause a member machine, then resume it
	Crash     = "crash"     // stop a member at once, then start it again
	Hibernate = "hibernate" // hibernate a member, then wake it
	Shrink    = "shrink"    // give a running member half its memory, then all of it back
	Isolate   = "isolate"   // cut a member off from the others
	Deafen    = "deafen"    // a member hears nothing from the others but can still dial out
	Slow      = "slow"      // a member's network adds 200 ms to everything it passes on
	Clock     = "clock"     // a member's clock jumps 30 s back, then is set right
	DiskFull  = "diskfull"  // a member's disk is filled, then emptied
)

// Kinds lists every fault kind, in order.
var Kinds = []string{None, Pause, Crash, Hibernate, Shrink, Isolate, Deafen, Slow, Clock, DiskFull}

func relay(id, cmd string) error {
	_, err := plat.Exec(context.Background(), id, "/scry", "relayctl", cmd)
	return err
}

func inside(id, script string) error {
	_, err := plat.Exec(context.Background(), id, "sh", "-c", script)
	return err
}

// Plan says what to do to one copy.
type Plan struct {
	Kind  string        `json:"kind"`
	Every time.Duration `json:"every"` // time between faults
	For   time.Duration `json:"for"`   // how long each fault lasts
	Seed  int64         `json:"seed"`
}

// Event is one fault that was done.
type Event struct {
	Kind   string `json:"kind"`
	Member string `json:"member"`
	AtMS   int64  `json:"at_ms"` // since the plan began
	ForMS  int64  `json:"for_ms"`
	Error  string `json:"error,omitempty"`
}

// Run carries out the plan against the members until ctx ends, then makes
// sure every member runs again. members maps names to machine ids.
func Run(ctx context.Context, p Plan, members map[string]string, names []string) []Event {
	var events []Event
	if p.Kind == None {
		<-ctx.Done()
		return events
	}
	rng := rand.New(rand.NewSource(p.Seed))
	start := time.Now()
	for {
		select {
		case <-ctx.Done():
			return events
		case <-time.After(p.Every):
		}
		name := names[rng.Intn(len(names))]
		id := members[name]
		ev := Event{Kind: p.Kind, Member: name, AtMS: time.Since(start).Milliseconds()}
		bg := context.Background() // undoing a fault must not be cut short
		var err error
		switch p.Kind {
		case Pause:
			if _, err = plat.Do(bg, "pause", id); err == nil {
				sleep(ctx, p.For)
				_, err = plat.Do(bg, "resume", id)
			}
		case Crash:
			if _, err = plat.Run(bg, "machine", "stop", id, "--force", "--wait"); err == nil {
				sleep(ctx, p.For)
				_, err = plat.Do(bg, "start", id)
			}
		case Hibernate:
			if _, err = plat.Do(bg, "hibernate", id); err == nil {
				sleep(ctx, p.For)
				_, err = plat.Do(bg, "wake", id)
			}
		case Shrink:
			var m plat.Machine
			if m, err = plat.Get(bg, id); err == nil {
				full := m.Shape.Memory
				if _, err = plat.Run(bg, "machine", "resize", id, "--memory", fmt.Sprint(full/2)); err == nil {
					sleep(ctx, p.For)
					_, err = plat.Run(bg, "machine", "resize", id, "--memory", fmt.Sprint(full))
				}
			}
		case Isolate, Deafen:
			if err = relay(id, p.Kind); err == nil {
				sleep(ctx, p.For)
				err = relay(id, "clear")
			}
		case Slow:
			if err = relay(id, "delay=200ms"); err == nil {
				sleep(ctx, p.For)
				err = relay(id, "clear")
			}
		case Clock:
			if err = inside(id, "date -s @$(( $(date +%s) - 30 ))"); err == nil {
				sleep(ctx, p.For)
				err = inside(id, "date -s @$(( $(date +%s) + 30 ))")
			}
		case DiskFull:
			if err = inside(id, "dd if=/dev/zero of=/data.fill bs=1M 2>/dev/null; sync; true"); err == nil {
				sleep(ctx, p.For)
				err = inside(id, "rm -f /data.fill; sync")
			}
		default:
			err = fmt.Errorf("unknown fault %q", p.Kind)
		}
		ev.ForMS = time.Since(start).Milliseconds() - ev.AtMS
		if err != nil {
			ev.Error = err.Error()
		}
		events = append(events, ev)
	}
}

// sleep waits d, but no longer than the context allows plus d: a fault
// that began is always given its full length.
func sleep(ctx context.Context, d time.Duration) {
	time.Sleep(d)
}

// Heal makes sure every member is running, whatever happened to it.
func Heal(members map[string]string) {
	var wg sync.WaitGroup
	for _, id := range members {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			m, err := plat.Get(context.Background(), id)
			if err != nil {
				return
			}
			if m.Phase == "running" {
				relay(id, "clear")
				inside(id, "rm -f /data.fill")
			}
			switch m.Phase {
			case "paused":
				plat.Do(context.Background(), "resume", id)
			case "hibernated":
				plat.Do(context.Background(), "wake", id)
			case "stopped":
				plat.Do(context.Background(), "start", id)
			}
		}(id)
	}
	wg.Wait()
}
