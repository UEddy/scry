// Package fault breaks a running cluster on a schedule: through the
// platform itself (pause, power cut, hibernate, shrinking memory), through
// the relay on a member (cut off, one-way, slow network), and inside the
// member (clock jump, full disk).
package fault

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"strings"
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
	Cut       = "cut"       // every connection a member has is broken at once; new ones may start straight away
	Slow      = "slow"      // a member's network adds 200 ms to everything it passes on
	Clock     = "clock"     // a member's clock jumps 30 s back, then is set right
	DiskFull  = "diskfull"  // a member's disk is filled, then emptied
	Kill      = "kill"      // kill the store's process on a member; it is started again after the fault's time
	Blackout  = "blackout"  // cut the power of every member at once, then start them all
	Move      = "move"      // move a member, running, to another server (needs two)
)

// HoldPrefix starts a step that holds back what its member sends to one
// peer: "hold>n2" for all of it, "hold>n2/peer" or "hold>n2/client" for one
// channel. It is used by the why step, not by the sweep.
const HoldPrefix = "hold>"

// Kinds lists every fault kind, in order.
var Kinds = []string{None, Pause, Crash, Hibernate, Shrink, Isolate, Deafen, Cut, Slow, Clock, DiskFull, Kill, Blackout, Move}

// Pair splits a kind such as "clock+deafen" into the two faults done
// together; a single kind is returned alone.
func Pair(kind string) []string {
	k := strings.SplitN(kind, "+", 2)
	if len(k) == 2 && k[0] != "" && k[1] != "" {
		return k
	}
	return []string{kind}
}

// Known says whether kind is a fault kind, or a pair of two.
func Known(kind string) bool {
	for _, k := range Pair(kind) {
		ok := false
		for _, n := range Kinds {
			ok = ok || (k == n && k != None)
		}
		if !ok && !(kind == None) {
			return false
		}
	}
	return true
}

// NeedsTwo lists the kinds that need more than one server.
var NeedsTwo = map[string]bool{Move: true}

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
	// Targets, when set, are the members the seeded faults land on.
	Targets []string `json:"targets,omitempty"`
	// Script, when set, is done instead of the seeded faults above.
	Script []Step `json:"script,omitempty"`
}

// Event is one fault that was done.
type Event struct {
	Kind   string `json:"kind"`
	Member string `json:"member"`
	AtMS   int64  `json:"at_ms"` // since the plan began
	ForMS  int64  `json:"for_ms"`
	Error  string `json:"error,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Step is one fault at a set time: a plan can be given as a script of
// steps, to do again exactly the faults of an earlier run, or some of them.
type Step struct {
	AtMS   int64  `json:"at_ms"`
	Member string `json:"member"`
	Kind   string `json:"kind"`
	ForMS  int64  `json:"for_ms"`
}

// Steps is a run's events as a script.
func Steps(events []Event, d time.Duration) []Step {
	var s []Step
	for _, e := range events {
		if e.Error == "" {
			s = append(s, Step{AtMS: e.AtMS, Member: e.Member, Kind: e.Kind, ForMS: d.Milliseconds()})
		}
	}
	return s
}

// Run carries out the plan against the members until ctx ends, then makes
// sure every member runs again. members maps names to machine ids.
func Run(ctx context.Context, p Plan, members map[string]string, names []string) []Event {
	var events []Event
	start := time.Now()
	var all []string
	for _, n := range names {
		all = append(all, members[n])
	}
	if p.Script != nil {
		// Each step starts at its own time, so steps that overlapped when
		// they were first done overlap again.
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, st := range p.Script {
			wait := time.Duration(st.AtMS)*time.Millisecond - time.Since(start)
			select {
			case <-ctx.Done():
				wg.Wait()
				return events
			case <-time.After(wait):
			}
			wg.Add(1)
			go func(st Step) {
				defer wg.Done()
				ev := do(ctx, st.Kind, st.Member, members[st.Member], time.Duration(st.ForMS)*time.Millisecond, start, all)
				mu.Lock()
				events = append(events, ev)
				mu.Unlock()
			}(st)
		}
		wg.Wait()
		<-ctx.Done()
		sort.Slice(events, func(i, j int) bool { return events[i].AtMS < events[j].AtMS })
		return events
	}
	if p.Kind == None {
		<-ctx.Done()
		return events
	}
	rng := rand.New(rand.NewSource(p.Seed))
	kinds := Pair(p.Kind)
	for {
		select {
		case <-ctx.Done():
			return events
		case <-time.After(p.Every):
		}
		if len(kinds) == 1 {
			pick := names
			if len(p.Targets) > 0 {
				pick = p.Targets
			}
			name := pick[rng.Intn(len(pick))]
			events = append(events, do(ctx, p.Kind, name, members[name], p.For, start, all))
			continue
		}
		// A pair: both faults at once, on two different members, so that
		// neither undoes the other.
		order := rng.Perm(len(names))
		evs := make([]Event, 2)
		var wg sync.WaitGroup
		for i := range kinds {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				name := names[order[i%len(order)]]
				evs[i] = do(ctx, kinds[i], name, members[name], p.For, start, all)
			}(i)
		}
		wg.Wait()
		events = append(events, evs...)
	}
}

// do carries out one fault; all is every member's machine, for faults that
// hit the whole cluster.
func do(ctx context.Context, kind, name, id string, d time.Duration, start time.Time, all []string) Event {
	if kind == Blackout {
		name = "all"
	}
	ev := Event{Kind: kind, Member: name, AtMS: time.Since(start).Milliseconds()}
	bg := context.Background() // undoing a fault must not be cut short
	var err error
	if to, ok := strings.CutPrefix(kind, HoldPrefix); ok {
		// Hold back what this member sends to one peer (optionally on one
		// channel), then let it all go: nothing is lost, only late.
		if err = relay(id, "hold-to="+to); err == nil {
			sleep(ctx, d)
			err = relay(id, "hold-to=")
		}
		ev.ForMS = d.Milliseconds()
		if err != nil {
			ev.Error = err.Error()
		}
		return ev
	}
	switch kind {
	case Pause:
		if _, err = plat.Do(bg, "pause", id); err == nil {
			sleep(ctx, d)
			_, err = plat.Do(bg, "resume", id)
		}
	case Move:
		var m plat.Machine
		var ws []string
		if m, err = plat.Get(bg, id); err == nil {
			if ws, err = plat.Workers(bg); err == nil {
				to := ""
				for _, w := range ws {
					if w != m.On {
						to = w
						break
					}
				}
				if to == "" {
					err = fmt.Errorf("a move needs a second server")
				} else {
					var took time.Duration
					took, err = plat.Move(bg, id, to)
					ev.Detail = fmt.Sprintf("%s to %s in %dms", m.On, to, took.Milliseconds())
				}
			}
		}
		sleep(ctx, d)
	case Crash:
		if _, err = plat.Run(bg, "machine", "stop", id, "--force", "--wait"); err == nil {
			sleep(ctx, d)
			_, err = plat.Do(bg, "start", id)
		}
	case Hibernate:
		if _, err = plat.Do(bg, "hibernate", id); err == nil {
			sleep(ctx, d)
			_, err = plat.Do(bg, "wake", id)
		}
	case Shrink:
		var m plat.Machine
		if m, err = plat.Get(bg, id); err == nil {
			full := m.Shape.Memory
			if _, err = plat.Run(bg, "machine", "resize", id, "--memory", fmt.Sprint(full/2)); err == nil {
				sleep(ctx, d)
				_, err = plat.Run(bg, "machine", "resize", id, "--memory", fmt.Sprint(full))
			}
		}
	case Isolate, Deafen:
		if err = relay(id, kind); err == nil {
			sleep(ctx, d)
			err = relay(id, "clear")
		}
	case Cut:
		// Isolated for an instant: the relay closes every connection the
		// member has, then lets new ones through again.
		if err = relay(id, Isolate); err == nil {
			sleep(ctx, 50*time.Millisecond)
			err = relay(id, "clear")
		}
		ev.ForMS = 50
	case Slow:
		if err = relay(id, "delay=200ms"); err == nil {
			sleep(ctx, d)
			err = relay(id, "clear")
		}
	case Clock:
		if err = inside(id, "date -s @$(( $(date +%s) - 30 ))"); err == nil {
			sleep(ctx, d)
			err = inside(id, "date -s @$(( $(date +%s) + 30 ))")
		}
	case DiskFull:
		if err = inside(id, "dd if=/dev/zero of=/data.fill bs=1M 2>/dev/null; sync; true"); err == nil {
			sleep(ctx, d)
			err = inside(id, "rm -f /data.fill; sync")
		}
	case Blackout:
		var wg sync.WaitGroup
		errs := make([]error, len(all))
		for i, m := range all {
			wg.Add(1)
			go func(i int, m string) {
				defer wg.Done()
				_, errs[i] = plat.Run(bg, "machine", "stop", m, "--force", "--wait")
			}(i, m)
		}
		wg.Wait()
		sleep(ctx, d)
		for i, m := range all {
			wg.Add(1)
			go func(i int, m string) {
				defer wg.Done()
				if _, e := plat.Do(bg, "start", m); errs[i] == nil {
					errs[i] = e
				}
			}(i, m)
		}
		wg.Wait()
		for _, e := range errs {
			if e != nil && err == nil {
				err = e
			}
		}
	case Kill:
		if err = inside(id, "touch /store.hold; kill -9 $(cat /store.pid 2>/dev/null) $(pidof store)"); err == nil {
			sleep(ctx, d)
			err = inside(id, "rm -f /store.hold")
		}
	default:
		err = fmt.Errorf("unknown fault %q", kind)
	}
	ev.ForMS = time.Since(start).Milliseconds() - ev.AtMS
	if err != nil {
		ev.Error = err.Error()
	}
	return ev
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
				inside(id, "rm -f /data.fill /store.hold")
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
