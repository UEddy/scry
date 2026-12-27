package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/UEddy/scry/internal/cluster"
	"github.com/UEddy/scry/internal/probe"
)

type probeAnswer struct {
	Healthy bool          `json:"healthy"`
	TookMS  int64         `json:"took_ms"`
	ReadyMS int64         `json:"ready_ms"` // until it answered a linearizable read
	Cluster probe.Cluster `json:"cluster"`
	Error   string        `json:"error,omitempty"`
}

type copyResult struct {
	Copy      int              `json:"copy"`
	StartMS   int64            `json:"start_ms"` // making the network and all four machines
	SettledMS int64            `json:"settled_ms"`
	Probe     probeAnswer      `json:"probe"`
	Logs      []string         `json:"logs,omitempty"`
	Pass      bool             `json:"pass"`
	SameTerm  bool             `json:"same_term"` // the leader from before the cut kept leading: no election was needed
	Cut       cluster.CutCheck `json:"cut_check"`
	Carry     *cluster.CarryOn `json:"carry_on,omitempty"`
}

type gateReport struct {
	Copies      int          `json:"copies"`
	Healthy     int          `json:"healthy_within"`
	WithinMS    int64        `json:"within_ms"`
	Origin      probeAnswer  `json:"origin"`
	Cut         *cluster.Cut `json:"cut"`
	Results     []copyResult `json:"results"`
	SettledP50  int64        `json:"settled_p50_ms"`
	SettledMax  int64        `json:"settled_max_ms"`
	AllCopiesMS int64        `json:"all_copies_started_ms"`
	Identical   *identity    `json:"identical,omitempty"`
	Error       string       `json:"error,omitempty"`
}

// identity is the check that every copy started from the same data: every
// member of every copy, and of the original, has one hash at one revision
// that all of them had reached.
type identity struct {
	Revision int64    `json:"revision"`
	Hash     uint32   `json:"hash"`
	Members  int      `json:"members_checked"`
	Agree    bool     `json:"agree"`  // every member answered, with one hash
	Differ   int      `json:"differ"` // members that answered with another hash
	Silent   int      `json:"silent"` // members or clusters whose answer did not come
	Odd      []string `json:"odd,omitempty"`
}

func checkIdentity(ctx context.Context, clusters []*cluster.Cluster, rev int64) *identity {
	id := &identity{Revision: rev, Agree: true}
	first := true
	for _, c := range clusters {
		var out []byte
		var err error
		for try := 0; try < 3; try++ { // a busy host can starve one answer
			if out, err = c.Client(ctx, 30*time.Second, "/scry", "probe", "--hash-at", fmt.Sprint(rev)); err == nil {
				break
			}
		}
		if err != nil {
			id.Silent++
			id.Agree = false
			id.Odd = append(id.Odd, c.Name+": "+err.Error())
			continue
		}
		var ms []probe.Member
		if err := json.Unmarshal(out, &ms); err != nil {
			id.Silent++
			id.Agree = false
			id.Odd = append(id.Odd, c.Name+": "+err.Error())
			continue
		}
		for _, m := range ms {
			if m.Error != "" {
				id.Silent++
				id.Agree = false
				id.Odd = append(id.Odd, fmt.Sprintf("%s %s: %s", c.Name, m.Endpoint, m.Error))
				continue
			}
			id.Members++
			if first {
				id.Hash, first = m.Hash, false
			} else if m.Hash != id.Hash {
				id.Differ++
				id.Agree = false
				id.Odd = append(id.Odd, fmt.Sprintf("%s %s: hash %d", c.Name, m.Endpoint, m.Hash))
			}
		}
	}
	return id
}

func askProbe(ctx context.Context, c *cluster.Cluster, within time.Duration) probeAnswer {
	args := []string{"/scry", "probe", "--within", within.String()}
	switch cluster.Target {
	case "nats":
		args = append(args, "--nats", "--endpoints", cluster.TargetEndpoints())
	case "rqlite":
		args = append(args, "--sql", "--endpoints", cluster.TargetEndpoints())
	case "openbao", "vault":
		args = append(args, "--bao", "--endpoints", cluster.TargetEndpoints())
	}
	out, err := c.Client(ctx, within+20*time.Second, args...)
	var a probeAnswer
	if err != nil {
		a.Error = err.Error()
		return a
	}
	if err := json.Unmarshal(out, &a); err != nil {
		a.Error = fmt.Sprintf("bad answer %q: %v", out, err)
	}
	return a
}
