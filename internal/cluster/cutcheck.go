package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/UEddy/scry/internal/plat"
)

// RelayState is what a machine's relay reports: whether it holds, and the
// bytes each connection between machines has carried each way.
type RelayState struct {
	Held    bool        `json:"held"`
	AtCut   bool        `json:"at_cut"`
	Conns   []RelayConn `json:"conns"`
	Live    []RelayConn `json:"live"`
	Resumed int64       `json:"resumed"`
	Resent  int64       `json:"resent"`
	Lost    int64       `json:"lost"`
	Resumes int64       `json:"vm_resumes"` // the machine's resumes, as virtax's guest module logs them; -1 when unknown
	ResumedAtMs int64   `json:"resumed_at_ms"` // host ms the resume-count first rose since the last hold

}

// RelayConn is one relayed connection's counts.
type RelayConn struct {
	Key  string `json:"key"`
	Dir  string `json:"dir"`
	Sent int64  `json:"sent"`
	Recv int64  `json:"recv"`
}

// CarryOn is how a copy's connections between machines fared after the
// cut: those open at the cut that are still the same connections, those
// that ended, those that are new, and the bytes sent again from what the
// relays kept (the bytes that were in flight at the cut).
type CarryOn struct {
	AtCut   int   `json:"at_cut"`
	Kept    int   `json:"kept"`
	Ended   int   `json:"ended"`
	New     int   `json:"new"`
	Resumed int64 `json:"resumed"`
	Resent  int64 `json:"resent"`
	Lost    int64 `json:"lost"`
}

// CarryOnOf compares the connections at the cut with those now.
func CarryOnOf(states map[string]RelayState) CarryOn {
	var co CarryOn
	at, now := map[string]bool{}, map[string]bool{}
	for _, st := range states {
		for _, c := range st.Conns {
			if c.Dir == "out" && !strings.HasPrefix(c.Key, "127.") {
				at[c.Key] = true
			}
		}
		for _, c := range st.Live {
			if c.Dir == "out" && !strings.HasPrefix(c.Key, "127.") {
				now[c.Key] = true
			}
		}
		co.Resumed += st.Resumed
		co.Resent += st.Resent
		co.Lost += st.Lost
	}
	co.AtCut = len(at)
	for k := range at {
		if now[k] {
			co.Kept++
		} else {
			co.Ended++
		}
	}
	for k := range now {
		if !at[k] {
			co.New++
		}
	}
	return co
}

// Relays sends one command (hold, release or count) to the relay of every
// machine at once and returns their states by machine name.
func Relays(ctx context.Context, c *Cluster, cmd string) (map[string]RelayState, error) {
	out := map[string]RelayState{}
	errs := make([]error, len(All))
	states := make([]RelayState, len(All))
	par(len(All), len(All), func(i int) {
		b, err := plat.Exec(ctx, c.Machines[All[i]].ID, "/scry", "relayctl", cmd)
		if err != nil {
			errs[i] = err
			return
		}
		errs[i] = json.Unmarshal(b, &states[i])
	})
	for i, n := range All {
		if errs[i] != nil {
			return out, fmt.Errorf("%s on %s: %w", cmd, n, errs[i])
		}
		out[n] = states[i]
	}
	return out, nil
}

// CutCheck is the check that a set of points is one instant of the whole
// cluster: no machine has received a byte that the machine at the other
// end of the connection has not yet sent.
type CutCheck struct {
	Machines   int      `json:"machines"`
	Held       int      `json:"held"`       // relays that were holding
	Pairs      int      `json:"pairs"`      // connections seen from both ends
	OneEnded   int      `json:"one_ended"`  // seen from one end only
	Bytes      int64    `json:"bytes"`      // carried over those connections before the cut
	InFlight   int64    `json:"in_flight"`  // sent and not yet received: lost at the cut
	Violations []string `json:"violations"` // received more than was sent
	OK         bool     `json:"ok"`
}

// Check compares every connection's counts from its two ends.
func Check(states map[string]RelayState) CutCheck {
	type end struct{ sent, recv int64 }
	outs, ins := map[string]end{}, map[string]end{}
	r := CutCheck{Machines: len(states)}
	for _, st := range states {
		if st.Held {
			r.Held++
		}
		for _, c := range st.Conns {
			if loopback(c.Key) {
				continue
			}
			if c.Dir == "out" {
				outs[c.Key] = end{c.Sent, c.Recv}
			} else {
				ins[c.Key] = end{c.Sent, c.Recv}
			}
		}
	}
	for k, o := range outs {
		i, ok := ins[k]
		if !ok {
			r.OneEnded++
			continue
		}
		r.Pairs++
		r.Bytes += o.sent + i.sent
		if i.recv > o.sent {
			r.Violations = append(r.Violations, fmt.Sprintf("%s: listener received %d, dialer sent %d", k, i.recv, o.sent))
		} else {
			r.InFlight += o.sent - i.recv
		}
		if o.recv > i.sent {
			r.Violations = append(r.Violations, fmt.Sprintf("%s: dialer received %d, listener sent %d", k, o.recv, i.sent))
		} else {
			r.InFlight += i.sent - o.recv
		}
	}
	for k := range ins {
		if _, ok := outs[k]; !ok {
			r.OneEnded++
		}
	}
	r.OK = len(r.Violations) == 0
	return r
}

func loopback(key string) bool { return strings.HasPrefix(key, "127.") }
