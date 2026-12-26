package cluster

import (
	"fmt"
	"math/rand"
	"testing"
)

// A made-up cluster: four machines, connections between them, each byte
// sent at some instant and received a little later. Each machine's point is
// taken at its own instant. The check must pass exactly when no machine's
// point holds a byte whose sending is not in the other end's point, and
// count as in flight what was sent but not yet received.
func TestCheckAgreesWithTheBytesOnTheWire(t *testing.T) {
	names := []string{"c", "n1", "n2", "n3"}
	caught, notOne := 0, 0
	for seed := 1; seed <= 2000; seed++ {
		rng := rand.New(rand.NewSource(int64(seed)))
		at := map[string]int64{}
		same := rng.Intn(2) == 0 // half the cuts are one instant for all
		for _, n := range names {
			at[n] = 1000
			if !same {
				at[n] += int64(rng.Intn(200)) - 100
			}
		}
		states := map[string]RelayState{}
		for _, n := range names {
			states[n] = RelayState{Held: true}
		}
		wantOK, wantFlight := true, int64(0)
		for c := 0; c < 6; c++ {
			from, to := names[rng.Intn(4)], names[rng.Intn(4)]
			if from == to {
				continue
			}
			key := fmt.Sprintf("10.0.0.%d:%d>10.0.0.%d:238%d", c, 40000+c, c+1, c)
			var dialSent, dialRecv, lisSent, lisRecv int64
			for b := 0; b < 50; b++ {
				sendAt := int64(rng.Intn(2000))
				recvAt := sendAt + int64(1+rng.Intn(30))
				size := int64(1 + rng.Intn(500))
				if rng.Intn(2) == 0 { // dialer to listener
					if sendAt <= at[from] {
						dialSent += size
					}
					if recvAt <= at[to] {
						lisRecv += size
						if sendAt > at[from] {
							wantOK = false
						}
					}
					if sendAt <= at[from] && recvAt > at[to] {
						wantFlight += size
					}
				} else { // listener to dialer
					if sendAt <= at[to] {
						lisSent += size
					}
					if recvAt <= at[from] {
						dialRecv += size
						if sendAt > at[to] {
							wantOK = false
						}
					}
					if sendAt <= at[to] && recvAt > at[from] {
						wantFlight += size
					}
				}
			}
			d, l := states[from], states[to]
			d.Conns = append(d.Conns, RelayConn{Key: key, Dir: "out", Sent: dialSent, Recv: dialRecv})
			l.Conns = append(l.Conns, RelayConn{Key: key, Dir: "in", Sent: lisSent, Recv: lisRecv})
			states[from], states[to] = d, l
		}
		r := Check(states)
		// Counts alone cannot see a byte received that was sent after the
		// point when, on the same connection and direction, an earlier byte
		// is still in flight: the totals can balance. So the check may pass
		// a cut that is not one instant, but it must never fail one that is.
		if same && !r.OK {
			t.Fatalf("seed %d: one instant failed the check: %v", seed, r.Violations)
		}
		if r.OK && wantOK && r.InFlight != wantFlight {
			t.Fatalf("seed %d: in flight %d, want %d", seed, r.InFlight, wantFlight)
		}
		if !wantOK && !r.OK {
			caught++
		}
		if !wantOK {
			notOne++
		}
	}
	t.Logf("cuts not at one instant: the check caught %d of %d", caught, notOne)
	if notOne == 0 || caught*10 < notOne*6 {
		t.Fatalf("caught %d of %d cuts that were not one instant", caught, notOne)
	}
}
