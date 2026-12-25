package main

import (
	"testing"
	"time"

	"github.com/UEddy/scry/internal/fault"
)

func TestWithHoldsOnePerFaultJoiningNearOnes(t *testing.T) {
	g := []fault.Step{{Kind: fault.Cut, Member: "n1", AtMS: 8000}, {Kind: fault.Cut, Member: "n2", AtMS: 8300}, {Kind: fault.Cut, Member: "n1", AtMS: 16000}}
	s := withHolds(g, fault.HoldPrefix+"n2", "n3", 250*time.Millisecond)
	var holds []fault.Step
	for _, x := range s {
		if x.Kind == fault.HoldPrefix+"n2" {
			holds = append(holds, x)
		}
	}
	if len(s) != 5 || len(holds) != 2 {
		t.Fatalf("got %d steps, %d holds: %+v", len(s), len(holds), s)
	}
	if holds[0].AtMS != 7750 || holds[0].ForMS != 800 || holds[1].AtMS != 15750 || holds[1].ForMS != 500 || holds[0].Member != "n3" {
		t.Fatalf("holds %+v", holds)
	}
}
