// Package probe asks every member of a cluster about its state: who it
// thinks leads, its revision, and the hash of its key space at one revision.
package probe

import (
	"context"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
)

// Member is one member's answer.
type Member struct {
	Endpoint string `json:"endpoint"`
	ID       uint64 `json:"id"`
	Leader   uint64 `json:"leader"`
	Term     uint64 `json:"raft_term"`
	Revision int64  `json:"revision"`
	Compact  int64  `json:"compact_revision"`
	Hash     uint32 `json:"hash"`
	Error    string `json:"error,omitempty"`
}

// Cluster is every member's answer, and whether they agree.
type Cluster struct {
	Members   []Member `json:"members"`
	Leader    uint64   `json:"leader"`     // the leader all members name; 0 if they disagree or have none
	HashAt    int64    `json:"hash_at"`    // the revision hashed
	HashAgree bool     `json:"hash_agree"` // every member has the same hash at HashAt
}

// Healthy says the cluster has one leader every member agrees on, and the
// same data at one revision.
func (c Cluster) Healthy() bool { return c.Leader != 0 && c.HashAgree }

// Ask queries every endpoint. Each endpoint is asked about itself only.
func Ask(ctx context.Context, endpoints []string, timeout time.Duration) Cluster {
	c := Cluster{}
	members := make([]Member, len(endpoints))
	clients := make([]*clientv3.Client, len(endpoints))
	for i, ep := range endpoints {
		members[i].Endpoint = ep
		cli, err := clientv3.New(clientv3.Config{Endpoints: []string{ep}, DialTimeout: timeout, Logger: zap.NewNop()})
		if err != nil {
			members[i].Error = err.Error()
			continue
		}
		clients[i] = cli
		defer cli.Close()
		sctx, cancel := context.WithTimeout(ctx, timeout)
		st, err := cli.Status(sctx, ep)
		cancel()
		if err != nil {
			members[i].Error = err.Error()
			continue
		}
		members[i].ID, members[i].Leader, members[i].Term = st.Header.MemberId, st.Leader, st.RaftTerm
		members[i].Revision = st.Header.Revision
	}
	// The leader everyone agrees on.
	leader := uint64(0)
	for i, m := range members {
		if m.Error != "" || m.Leader == 0 || (i > 0 && leader != 0 && m.Leader != leader) {
			leader = 0
			break
		}
		leader = m.Leader
	}
	c.Leader = leader
	// Hash every member at the lowest revision any of them has.
	var at int64
	for _, m := range members {
		if m.Error == "" && (at == 0 || m.Revision < at) {
			at = m.Revision
		}
	}
	c.HashAt = at
	agree, first := at > 0, true
	var h0 uint32
	for i := range members {
		if clients[i] == nil || members[i].Error != "" {
			agree = false
			continue
		}
		hctx, cancel := context.WithTimeout(ctx, timeout)
		resp, err := clients[i].HashKV(hctx, members[i].Endpoint, at)
		cancel()
		if err != nil {
			members[i].Error = fmt.Sprintf("hashkv: %v", err)
			agree = false
			continue
		}
		members[i].Hash, members[i].Compact = resp.Hash, resp.CompactRevision
		if first {
			h0, first = resp.Hash, false
		} else if resp.Hash != h0 {
			agree = false
		}
	}
	c.HashAgree = agree
	c.Members = members
	return c
}

// Wait asks until the cluster is healthy or the time is up, and returns the
// last answer and how long it took.
func Wait(ctx context.Context, endpoints []string, within time.Duration) (Cluster, time.Duration, bool) {
	start := time.Now()
	deadline := start.Add(within)
	for {
		left := time.Until(deadline)
		per := time.Second
		if left < per {
			per = left
		}
		if per <= 0 {
			per = 200 * time.Millisecond
		}
		c := Ask(ctx, endpoints, per)
		if c.Healthy() {
			return c, time.Since(start), true
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return c, time.Since(start), false
		}
		time.Sleep(100 * time.Millisecond)
	}
}
