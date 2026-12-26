package main

import (
	"fmt"
	"strings"

	"github.com/UEddy/scry/internal/fault"
)

type copyRun struct {
	Copy     int           `json:"copy"`
	Plan     fault.Plan    `json:"plan"`
	Events   []fault.Event `json:"events"`
	Settled  probeAnswer   `json:"settled"`
	Healed   probeAnswer   `json:"healed"`
	Verdicts []verdict     `json:"verdicts"`
	Broken   bool          `json:"broken"`            // a checker found lost or reordered data
	Invalid  bool          `json:"invalid,omitempty"` // the copy could not be judged: its final read did not run
	Error    string        `json:"error,omitempty"`
}

type replayResult struct {
	Of     int        `json:"of"`
	Plan   fault.Plan `json:"plan"`
	Runs   int        `json:"runs"`
	Again  int        `json:"failed_again"`
	Copies []int      `json:"copies"`
}

func summary(r copyRun) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("%d faults", len(r.Events)))
	for _, v := range r.Verdicts {
		if v.LockSet != nil {
			parts = append(parts, "lock: "+v.LockSet.Summary())
		}
		if v.Register != nil {
			parts = append(parts, fmt.Sprintf("register: %d ops, one order: %s", v.Register.Ops, v.Register.Ordered))
			if n := len(v.Register.Ghosts); n > 0 {
				g := v.Register.Ghosts[0]
				parts = append(parts, fmt.Sprintf("%d writes refused but read later, the first a cas by process %d at %.3f-%.3fs whose value %s process %d read at %.3fs",
					n, g.Process, float64(g.Call)/1e9, float64(g.Return)/1e9, g.Value, g.ReadBy, float64(g.ReadAt)/1e9))
			}
			if n := len(v.Register.Twice); n > 0 {
				t := v.Register.Twice[0]
				parts = append(parts, fmt.Sprintf("%d writes sent once took effect twice, the first by process %d at %.3f-%.3fs of %s, replaced with %s by process %d by %.3fs, yet in place again for a %s by process %d at %.3fs",
					n, t.Process, float64(t.Call)/1e9, float64(t.Return)/1e9, t.Value, t.Replaced, t.By, float64(t.ByEnd)/1e9, t.SeenHow, t.SeenBy, float64(t.SeenAt)/1e9))
			}
			if n := len(v.Register.Stale); n > 0 {
				st := v.Register.Stale[0]
				parts = append(parts, fmt.Sprintf("%d stale reads, the first by process %d at %.3fs saw %s, written by %.3fs, though %s was confirmed by %.3fs",
					n, st.Process, float64(st.ReadAt)/1e9, st.Got, float64(st.OldEnd)/1e9, st.Newer, float64(st.NewerEnd)/1e9))
			}
		}
	}
	if r.Error != "" {
		parts = append(parts, "error: "+r.Error)
	}
	return strings.Join(parts, "; ")
}
