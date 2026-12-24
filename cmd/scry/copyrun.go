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
	Broken   bool          `json:"broken"` // a checker found lost or reordered data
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
		}
	}
	if r.Error != "" {
		parts = append(parts, "error: "+r.Error)
	}
	return strings.Join(parts, "; ")
}
