package main

import (
	"testing"

	"github.com/UEddy/scry/internal/fault"
)

func TestDdmin(t *testing.T) {
	var steps []fault.Step
	for i := 0; i < 9; i++ {
		steps = append(steps, fault.Step{AtMS: int64(i)})
	}
	// Breaks only when both step 2 and step 6 are in.
	fails := func(s []fault.Step) bool {
		a, b := false, false
		for _, x := range s {
			a = a || x.AtMS == 2
			b = b || x.AtMS == 6
		}
		return a && b
	}
	got := ddmin(steps, fails)
	if len(got) != 2 || got[0].AtMS != 2 || got[1].AtMS != 6 {
		t.Fatalf("ddmin: %+v", got)
	}
	lo, hi := wilson(12, 12)
	if lo < 0.7 || hi != 1 {
		t.Fatalf("wilson 12/12: %v %v", lo, hi)
	}
}
