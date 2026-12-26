package main

import (
	"math/rand"
	"testing"

	"github.com/UEddy/scry/internal/fault"
)

// A made-up broken copy for blame: ten faults, of which the guilty ones
// (all of them together) break a copy with chance hit; any script without
// them breaks with chance base, as a copy of one point breaks now and then
// with no fault at all. Blame has to name the guilty faults and only them.
func simCopy() copyRun {
	var ev []fault.Event
	for i := 0; i < 10; i++ {
		ev = append(ev, fault.Event{AtMS: int64(8000 * (i + 1)), Member: []string{"n1", "n2", "n3"}[i%3], Kind: fault.Cut})
	}
	return copyRun{Copy: 1, Events: ev, Plan: fault.Plan{For: 0}}
}

func simBlameTry(rng *rand.Rand, guilty []int, base, hit float64) func([]fault.Step, int) (int, int) {
	return func(script []fault.Step, runs int) (int, int) {
		has := 0
		for _, gi := range guilty {
			for _, s := range script {
				if s.AtMS == int64(8000*(gi+1)) && s.Kind == fault.Cut {
					has++
					break
				}
			}
		}
		p := base
		if has == len(guilty) {
			p = hit
		}
		k := 0
		for i := 0; i < runs; i++ {
			if rng.Float64() < p {
				k++
			}
		}
		return k, runs
	}
}

func simBlame(t *testing.T, seeds, runs int, guilty []int, base, hit float64) (exact, wrong, super, none, copies int) {
	defer quiet(t)()
	for seed := 1; seed <= seeds; seed++ {
		rng := rand.New(rand.NewSource(int64(seed)))
		b := blame(simCopy(), runs, simBlameTry(rng, guilty, base, hit))
		copies += b.Copies
		if len(b.Guilty) == 0 {
			none++
			continue
		}
		want := map[int64]bool{}
		for _, gi := range guilty {
			want[int64(8000*(gi+1))] = true
		}
		got := 0
		bad := false
		for _, s := range b.Guilty {
			if want[s.AtMS] {
				got++
			} else {
				bad = true
			}
		}
		if got == len(guilty) && !bad {
			exact++
		} else if got < len(guilty) {
			wrong++ // names a set without the cause: false
		} else {
			super++ // the cause and more: true, not smallest
		}
	}
	return exact, wrong, super, none, copies / seeds
}

func TestBlameNamesTheGuiltyFaults(t *testing.T) {
	for _, g := range [][]int{{6}, {2, 7}} {
		exact, wrong, _, _, _ := simBlame(t, 100, 10, g, 0.05, 0.6)
		t.Logf("guilty %v, 5%% broken without them, 60%% with: named exactly %d of 100, a set without them %d of 100", g, exact, wrong)
		if exact < 90 || wrong > 2 {
			t.Fatalf("guilty %v: exact %d, wrong %d", g, exact, wrong)
		}
	}
}

func TestBlameNamesNothingWhenNoFaultMatters(t *testing.T) {
	_, wrong, super, _, _ := simBlame(t, 200, 10, []int{99}, 0.2, 0.2)
	if wrong+super > 4 {
		t.Fatalf("named faults where none matter in %d of 200", wrong+super)
	}
}

// TestBlamePower prints how often blame names the guilty faults exactly,
// a set without them, the cause with more besides, or nothing. A table for
// reading, run with -v; it fails nothing.
func TestBlamePower(t *testing.T) {
	if testing.Short() {
		t.Skip("table only")
	}
	t.Log("guilty | broken without | with | copies a set | exact | without the cause | cause and more | nothing | copies in all")
	for _, g := range [][]int{{6}, {2, 7}} {
		for _, e := range [][2]float64{{0.0, 0.6}, {0.05, 0.6}, {0.1, 0.4}, {0.05, 0.3}} {
			for _, runs := range []int{6, 10} {
				ex, wr, su, no, c := simBlame(t, 100, runs, g, e[0], e[1])
				t.Logf("%v | %.0f%% | %.0f%% | %d | %d | %d | %d | %d | %d", g, 100*e[0], 100*e[1], runs, ex, wr, su, no, c)
			}
		}
	}
}
