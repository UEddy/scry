// Package fault breaks a running cluster through the platform itself:
// pausing, stopping or hibernating its member machines on a schedule.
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
)

// Kinds lists every fault kind, in order.
var Kinds = []string{None, Pause, Crash, Hibernate}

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
