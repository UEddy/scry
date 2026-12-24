package fault

import "testing"

func TestPair(t *testing.T) {
	for _, c := range []struct {
		kind string
		n    int
		ok   bool
	}{{"clock", 1, true}, {"clock+deafen", 2, true}, {"none", 1, true}, {"clock+nope", 2, false}, {"none+clock", 2, false}, {"x", 1, false}} {
		if got := len(Pair(c.kind)); got != c.n {
			t.Errorf("Pair(%q) has %d kinds, want %d", c.kind, got, c.n)
		}
		if got := Known(c.kind); got != c.ok {
			t.Errorf("Known(%q) = %v, want %v", c.kind, got, c.ok)
		}
	}
}
