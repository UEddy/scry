package cluster

import "testing"

func st(held bool, conns ...[4]any) RelayState {
	var r RelayState
	r.Held = held
	for _, c := range conns {
		r.Conns = append(r.Conns, struct {
			Key  string `json:"key"`
			Dir  string `json:"dir"`
			Sent int64  `json:"sent"`
			Recv int64  `json:"recv"`
		}{c[0].(string), c[1].(string), int64(c[2].(int)), int64(c[3].(int))})
	}
	return r
}

func TestCheck(t *testing.T) {
	k := "10.0.0.1:5000>10.0.0.2:2382"
	ok := Check(map[string]RelayState{
		"n1": st(true, [4]any{k, "out", 100, 40}),
		"n2": st(true, [4]any{k, "in", 50, 90}, [4]any{"127.0.0.1:9>127.0.2.2:2392", "in", 5, 5}),
	})
	if !ok.OK || ok.Pairs != 1 || ok.InFlight != 20 || ok.Bytes != 150 {
		t.Fatalf("consistent counts: %+v", ok)
	}
	bad := Check(map[string]RelayState{
		"n1": st(true, [4]any{k, "out", 80, 40}),
		"n2": st(true, [4]any{k, "in", 50, 90}),
	})
	if bad.OK || len(bad.Violations) != 1 {
		t.Fatalf("received more than sent must fail: %+v", bad)
	}
	notHeld := Check(map[string]RelayState{"n1": st(false), "n2": st(true)})
	if notHeld.Held != 1 {
		t.Fatalf("held count: %+v", notHeld)
	}
}
