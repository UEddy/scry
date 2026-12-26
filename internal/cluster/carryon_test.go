package cluster

import "testing"

func TestCheckCatchesTheDialerReceivingMoreThanSent(t *testing.T) {
	k := "10.0.0.1:5000>10.0.0.2:2382"
	r := Check(map[string]RelayState{
		"n1": st(true, [4]any{k, "out", 100, 95}),
		"n2": st(true, [4]any{k, "in", 90, 100}),
	})
	if r.OK || len(r.Violations) != 1 || r.InFlight != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCheckCountsConnectionsSeenFromOneEnd(t *testing.T) {
	r := Check(map[string]RelayState{
		"n1": st(true, [4]any{"10.0.0.1:1>10.0.0.2:2", "out", 10, 0}),
		"n2": st(true, [4]any{"10.0.0.3:1>10.0.0.2:2", "in", 0, 10}),
	})
	if !r.OK || r.Pairs != 0 || r.OneEnded != 2 || r.Bytes != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCheckOfAnEmptyCutIsOK(t *testing.T) {
	if r := Check(map[string]RelayState{}); !r.OK || r.Machines != 0 {
		t.Fatalf("%+v", r)
	}
}

func live(r RelayState, keys ...string) RelayState {
	for _, k := range keys {
		r.Live = append(r.Live, RelayConn{Key: k, Dir: "out"})
	}
	return r
}

func TestCarryOnSortsConnectionsKeptEndedAndNew(t *testing.T) {
	a, b, c := "10.0.0.1:1>10.0.0.2:2", "10.0.0.1:3>10.0.0.3:2", "10.0.0.2:5>10.0.0.3:2"
	n1 := live(st(true, [4]any{a, "out", 1, 1}, [4]any{b, "out", 1, 1}, [4]any{"127.0.0.1:1>127.0.2.1:2", "out", 1, 1}), a)
	n1.Resent, n1.Resumed, n1.Lost = 300, 2, 0
	n2 := live(st(true), c, "127.0.0.1:9>127.0.2.2:2")
	co := CarryOnOf(map[string]RelayState{"n1": n1, "n2": n2})
	if co.AtCut != 2 || co.Kept != 1 || co.Ended != 1 || co.New != 1 || co.Resent != 300 || co.Resumed != 2 || co.Lost != 0 {
		t.Fatalf("%+v", co)
	}
}
