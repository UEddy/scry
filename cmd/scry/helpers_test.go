package main

import (
	"math"
	"testing"
	"time"

	"github.com/UEddy/scry/internal/fault"
)

func TestDescribe(t *testing.T) {
	s := []fault.Step{
		{Kind: fault.Pause, Member: "n3", AtMS: 46200, ForMS: 8000},
		{Kind: fault.Cut, Member: "n1", AtMS: 24800},
		{Kind: fault.HoldPrefix + "n1/peer", Member: "n2", AtMS: 24550, ForMS: 500},
	}
	want := "pause n3 at 46.2s for 8.0s, cut n1 at 24.8s, hold back n2 to n1/peer at 24.6s for 0.5s"
	if got := describe(s); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	if describe(nil) != "no fault" {
		t.Fatal("empty")
	}
}

func TestWilsonBoundsHoldTheRate(t *testing.T) {
	for _, c := range [][2]int{{0, 10}, {3, 10}, {10, 10}, {1, 200}, {57, 100}} {
		lo, hi := wilson(c[0], c[1])
		p := float64(c[0]) / float64(c[1])
		if lo < 0 || hi > 1 || lo > p || hi < p {
			t.Errorf("%d of %d: %.3f..%.3f", c[0], c[1], lo, hi)
		}
	}
	if lo, hi := wilson(0, 0); lo != 0 || hi != 1 {
		t.Error("no copies")
	}
	// 4 of 10 is about 17% to 69%.
	if lo, hi := wilson(4, 10); math.Abs(lo-0.168) > 0.005 || math.Abs(hi-0.687) > 0.005 {
		t.Errorf("4 of 10: %.3f..%.3f", lo, hi)
	}
}

func TestSpanOfTakesTheStartsThatBroke(t *testing.T) {
	g := fault.Step{Kind: fault.Pause, Member: "n1", AtMS: 30000, ForMS: 8000}
	var tried []blameTest
	for _, off := range []int64{-4000, -2000, 0, 2000, 4000} {
		s := g
		s.AtMS += off
		k := 0
		if off >= -2000 && off <= 2000 {
			k = 8
		}
		tried = append(tried, blameTest{What: describe([]fault.Step{s}), Runs: 10, Broken: k})
	}
	from, to, ok := spanOf(g, tried, func(k, n int) bool { return k > n/2 })
	if !ok || from != 28000 || to != 32000 {
		t.Fatalf("%d..%d %v", from, to, ok)
	}
	if _, _, ok := spanOf(g, tried, func(k, n int) bool { return false }); ok {
		t.Fatal("found with nothing breaking")
	}
}

func TestScriptDuration(t *testing.T) {
	s := []fault.Step{{AtMS: 1000, ForMS: 8000}, {AtMS: 20000, ForMS: 500}, {AtMS: 15000, ForMS: 9000}}
	if d := scriptDuration(s, 10*time.Second); d != 34*time.Second {
		t.Fatal(d)
	}
	if d := scriptDuration(nil, 5*time.Second); d != 35*time.Second {
		t.Fatal("control:", d)
	}
}

func TestSplitAndComplementCoverEveryStepOnce(t *testing.T) {
	var s []fault.Step
	for i := 0; i < 7; i++ {
		s = append(s, fault.Step{AtMS: int64(i)})
	}
	for n := 1; n <= 8; n++ {
		chunks := split(s, n)
		total := 0
		for i, c := range chunks {
			total += len(c)
			if len(complement(chunks, i))+len(c) != len(s) {
				t.Fatalf("n %d chunk %d", n, i)
			}
		}
		if total != len(s) {
			t.Fatalf("n %d: %d steps", n, total)
		}
	}
}

func TestBar(t *testing.T) {
	if bar(0, 0) != "...................." || bar(10, 10) != "####################" || bar(1, 4) != "#####..............." {
		t.Fatal(bar(1, 4))
	}
}

func TestVia(t *testing.T) {
	eps := "http://n1:2391,http://n2:2392,http://n3:2393"
	if got := via(eps, "n2"); got != "http://n2:2392" {
		t.Fatal(got)
	}
	if got := via(eps, "n3,n1"); got != "http://n1:2391,http://n3:2393" {
		t.Fatal(got)
	}
	if via(eps, "") != eps || via("n1:2391,n2:2392", "n2") != "n2:2392" {
		t.Fatal("all, or without a scheme")
	}
}
