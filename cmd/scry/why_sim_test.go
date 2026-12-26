package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/UEddy/scry/internal/fault"
)

// A made-up system for the why step: the guilty faults break a copy with
// chance base, unless the one link that carries the cause is held back
// around them, when it breaks with chance held. Holding any other link
// changes nothing. The why step has to name that link, and only it.
type simLink struct{ from, to, ch string }

func simTry(rng *rand.Rand, cause *simLink, base, held float64) func([]fault.Step, int) (int, int) {
	return func(script []fault.Step, runs int) (int, int) {
		p := base
		for _, s := range script {
			if !strings.HasPrefix(s.Kind, fault.HoldPrefix) || cause == nil {
				continue
			}
			to, ch, _ := strings.Cut(strings.TrimPrefix(s.Kind, fault.HoldPrefix), "/")
			if s.Member == cause.from && to == cause.to && (ch == "" || ch == cause.ch) {
				p = held
			}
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

func quiet(t *testing.T) func() {
	old := os.Stdout
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = null
	return func() { os.Stdout = old; null.Close() }
}

var simGuilty = []fault.Step{{Kind: fault.Cut, Member: "n1", AtMS: 24800}, {Kind: fault.Cut, Member: "n2", AtMS: 33200}}

// simWhy runs the why step on seeds made-up systems and counts how often it
// named the cause (and nothing else), and how often it named any wrong link.
func simWhy(t *testing.T, seeds, runs int, cause *simLink, base, held float64, channels bool) (right, wrong, copies int) {
	defer quiet(t)()
	for seed := 1; seed <= seeds; seed++ {
		rng := rand.New(rand.NewSource(int64(seed)))
		w := why(1, simGuilty, runs, 250*time.Millisecond, channels, simTry(rng, cause, base, held))
		copies += w.Copies
		gotRight, gotWrong := false, false
		for _, l := range w.Links {
			if !l.Holds {
				continue
			}
			if cause != nil && l.From == cause.from && l.To == cause.to && (l.Channel == "" || l.Channel == cause.ch) {
				gotRight = true
			} else {
				gotWrong = true
			}
		}
		if gotRight {
			right++
		}
		if gotWrong {
			wrong++
		}
	}
	return right, wrong, copies / seeds
}

func TestWhyNamesTheOneLinkThatCarriesTheCause(t *testing.T) {
	cause := &simLink{"n2", "n1", "peer"}
	right, wrong, copies := simWhy(t, 50, 24, cause, 0.5, 0.05, true)
	t.Logf("cause n2 to n1 (their own traffic), 50%% broken without the hold, 5%% with it, 24 copies a link: named in %d of 50, a wrong link in %d of 50, %d copies each", right, wrong, copies)
	if right < 45 {
		t.Fatalf("named the cause in only %d of 50", right)
	}
	if wrong > 2 {
		t.Fatalf("named a wrong link in %d of 50", wrong)
	}
}

func TestWhyNamesNothingWhenNoLinkMatters(t *testing.T) {
	for _, ch := range []bool{true, false} {
		_, wrong, _ := simWhy(t, 300, 24, nil, 0.4, 0.4, ch)
		t.Logf("no link matters, 40%% broken, channels %v: a link named in %d of 300", ch, wrong)
		if wrong > 9 {
			t.Fatalf("named a link where none matters in %d of 300", wrong)
		}
	}
}

// TestWhyPower prints how often the why step names the cause, and how
// often a wrong link, for a range of copies a link and effect sizes. It is
// a table for reading, run with -v; it fails nothing.
func TestWhyPower(t *testing.T) {
	if testing.Short() {
		t.Skip("table only")
	}
	cause := &simLink{"c", "n1", ""}
	t.Log("copies a link | broken without hold | with hold | cause named | wrong link named | copies in all")
	for _, runs := range []int{10, 16, 24, 32} {
		for _, e := range [][2]float64{{0.5, 0.05}, {0.5, 0.2}, {0.3, 0.05}, {0.15, 0.0}} {
			right, wrong, copies := simWhy(t, 100, runs, cause, e[0], e[1], false)
			t.Log(fmt.Sprintf("%d | %.0f%% | %.0f%% | %d of 100 | %d of 100 | %d", runs, 100*e[0], 100*e[1], right, wrong, copies))
		}
	}
}

func TestWhySpendsNothingOnARareFailure(t *testing.T) {
	defer quiet(t)()
	calls := 0
	try := func(s []fault.Step, runs int) (int, int) { calls++; return 1, runs }
	w := why(1, simGuilty, 24, 250*time.Millisecond, true, try)
	if !w.TooRare || calls != 1 || len(w.Links) != 0 || w.Copies != 24 {
		t.Fatalf("too rare %v, %d tries, %d links, %d copies", w.TooRare, calls, len(w.Links), w.Copies)
	}
}

func TestWhyNearAgainstAll(t *testing.T) {
	defer func(v bool) { whyNear = v }(whyNear)
	old := simGuilty
	defer func() { simGuilty = old }()
	simGuilty = []fault.Step{{Kind: fault.Cut, Member: "n1", AtMS: 6400}, {Kind: fault.Cut, Member: "n1", AtMS: 9800}}
	for _, nearOnly := range []bool{false, true} {
		whyNear = nearOnly
		for _, runs := range []int{24, 48} {
			for _, e := range [][2]float64{{0.2, 0.0}, {0.3, 0.05}} {
				r, w, c := simWhy(t, 100, runs, &simLink{"n2", "n1", "peer"}, e[0], e[1], false)
				_, nw, _ := simWhy(t, 200, runs, nil, e[0], e[0], false)
				t.Logf("near %v runs %d %.0f%%->%.0f%%: right %d/100 wrong %d/100 copies %d; null wrong %d/200", nearOnly, runs, 100*e[0], 100*e[1], r, w, c, nw)
			}
		}
	}
}

func TestCopiesToShow(t *testing.T) {
	for _, c := range [][4]int{{12, 24, 24, 24}, {3, 24, 24, 48}, {1, 24, 24, 0}, {0, 24, 24, 0}, {2, 24, 24, 72}} {
		if got := copiesToShow(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("%d of %d, %d a link: %d, want %d", c[0], c[1], c[2], got, c[3])
		}
	}
}

func TestWhyRareButStrong(t *testing.T) {
	r, w, c := simWhy(t, 100, 24, &simLink{"c", "n1", ""}, 0.125, 0.0, false)
	t.Logf("12.5%% broken, never with the link held, 24 copies asked: named %d of 100, wrong %d, %d copies", r, w, c)
}
