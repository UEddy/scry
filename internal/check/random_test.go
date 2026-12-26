package check

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
	"time"

	"github.com/UEddy/scry/internal/history"
)

// simHistory makes a history that is linearizable by construction: each
// operation takes effect at a random instant between its call and its
// return, on a register per key, and its result is what the register gave
// at that instant. Some writes get no answer (unknown): those either took
// effect or never did. Values are unique, as Scry's workloads write them.
func simHistory(rng *rand.Rand, procs, perProc int) []history.Op {
	type ev struct {
		op      history.Op
		at      int64
		applied bool
	}
	var evs []*ev
	n := 0
	for p := 0; p < procs; p++ {
		t := int64(rng.Intn(5))
		for i := 0; i < perProc; i++ {
			call := t + int64(1+rng.Intn(4))
			at := call + int64(1+rng.Intn(8))
			ret := at + int64(1+rng.Intn(8))
			t = ret
			key := fmt.Sprintf("k%d", rng.Intn(2))
			e := &ev{at: at, applied: true}
			switch r := rng.Intn(10); {
			case r < 4:
				e.op = history.Op{Process: p, Kind: "get", Key: key}
			case r < 7:
				n++
				e.op = history.Op{Process: p, Kind: "put", Key: key, Value: fmt.Sprintf("v%d", n)}
			default:
				n++
				e.op = history.Op{Process: p, Kind: "cas", Key: key, Value: fmt.Sprintf("v%d", n)}
			}
			e.op.Call, e.op.Return = call, ret
			if e.op.Kind != "get" && rng.Intn(8) == 0 {
				e.op.Outcome = history.Unknown
				e.applied = rng.Intn(2) == 0
			}
			evs = append(evs, e)
		}
	}
	byAt := append([]*ev(nil), evs...)
	sort.SliceStable(byAt, func(i, j int) bool { return byAt[i].at < byAt[j].at })
	reg := map[string]string{}
	past := map[string][]string{}
	for _, e := range byAt {
		o := &e.op
		cur, has := reg[o.Key]
		switch o.Kind {
		case "get":
			o.Outcome, o.Read, o.Found = history.OK, cur, has
		case "put":
			if e.applied {
				reg[o.Key] = o.Value
				past[o.Key] = append(past[o.Key], o.Value)
			}
			if o.Outcome == "" {
				o.Outcome = history.OK
			}
		case "cas":
			// Expect what is there now, or an older value, as clients that
			// read a moment ago do.
			o.Expect = cur
			if ps := past[o.Key]; len(ps) > 0 && rng.Intn(3) == 0 {
				o.Expect = ps[rng.Intn(len(ps))]
			}
			if !has {
				o.Expect = "v0"
			}
			ok := has && o.Expect == cur
			if o.Outcome == history.Unknown {
				if ok && e.applied {
					reg[o.Key] = o.Value
					past[o.Key] = append(past[o.Key], o.Value)
				}
				break
			}
			if ok {
				reg[o.Key] = o.Value
				past[o.Key] = append(past[o.Key], o.Value)
				o.Outcome = history.OK
			} else {
				o.Outcome = history.Fail
			}
		}
	}
	ops := make([]history.Op, len(evs))
	for i, e := range evs {
		ops[i] = e.op
	}
	return ops
}

// No legal history may be called broken: not by the search, and not by
// the three rules that name stale reads, ghost writes and writes taking
// effect twice, which answer before any search.
func TestRegisterNeverFlagsALegalHistory(t *testing.T) {
	for seed := 1; seed <= 3000; seed++ {
		rng := rand.New(rand.NewSource(int64(seed)))
		h := simHistory(rng, 3+seed%6, 8+seed%17)
		r, _ := Register(h, 5*time.Second, "")
		if r.Ordered != "yes" {
			t.Fatalf("seed %d: a legal history read as %q (stale %d, ghosts %d, twice %d)", seed, r.Ordered, len(r.Stale), len(r.Ghosts), len(r.Twice))
		}
	}
}

// Every legal history made illegal by one read of an overwritten value is
// caught.
func TestRegisterCatchesAnOldReadPlantedInALegalHistory(t *testing.T) {
	planted := 0
	for seed := 1; seed <= 3000 && planted < 1000; seed++ {
		rng := rand.New(rand.NewSource(int64(seed)))
		h := simHistory(rng, 5, 14)
		// A confirmed put of A, then a confirmed put of B that began after
		// A's answer, then a get that began after B's answer: make it read A.
		var a, b *history.Op
		gi := -1
		for i := range h {
			if h[i].Kind != "put" || h[i].Outcome != history.OK {
				continue
			}
			for j := range h {
				if h[j].Kind == "put" && h[j].Outcome == history.OK && h[j].Key == h[i].Key && h[j].Call > h[i].Return {
					for k := range h {
						if h[k].Kind == "get" && h[k].Key == h[i].Key && h[k].Call > h[j].Return {
							a, b, gi = &h[i], &h[j], k
							break
						}
					}
				}
				if gi >= 0 {
					break
				}
			}
			if gi >= 0 {
				break
			}
		}
		if gi < 0 {
			continue
		}
		_ = b
		h[gi].Read, h[gi].Found = a.Value, true
		planted++
		if r, _ := Register(h, 5*time.Second, ""); r.Ordered != "no" {
			t.Fatalf("seed %d: an old read planted, read as %q", seed, r.Ordered)
		}
	}
	if planted < 500 {
		t.Fatalf("only %d histories to plant in", planted)
	}
}
