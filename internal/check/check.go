// Package check judges recorded histories: whether the register workload's
// operations fit one order, and lost updates in the lock workload.
package check

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/UEddy/scry/internal/history"
	"github.com/UEddy/scry/internal/workload"
	"github.com/anishathalye/porcupine"
)

type regInput struct {
	kind, key, value, expect string
}

type regOutput struct {
	outcome string
	found   bool
	read    string
}

const absent = "\x00absent"

var registerModel = porcupine.Model{
	Partition: func(history []porcupine.Operation) [][]porcupine.Operation {
		byKey := map[string][]porcupine.Operation{}
		var keys []string
		for _, op := range history {
			k := op.Input.(regInput).key
			if _, ok := byKey[k]; !ok {
				keys = append(keys, k)
			}
			byKey[k] = append(byKey[k], op)
		}
		sort.Strings(keys)
		out := make([][]porcupine.Operation, 0, len(keys))
		for _, k := range keys {
			out = append(out, byKey[k])
		}
		return out
	},
	Init: func() interface{} { return absent },
	Step: func(state, input, output interface{}) (bool, interface{}) {
		s, in, out := state.(string), input.(regInput), output.(regOutput)
		switch in.kind {
		case "get":
			if out.found {
				return s == out.read, s
			}
			return s == absent, s
		case "put":
			return true, in.value
		case "cas":
			matches := s != absent && s == in.expect
			switch out.outcome {
			case history.OK:
				if matches {
					return true, in.value
				}
				return false, s
			case history.Fail:
				return !matches, s
			default: // unknown: if it took effect, it did so only when it matched
				if matches {
					return true, in.value
				}
				return true, s
			}
		}
		return false, s
	},
	DescribeOperation: func(input, output interface{}) string {
		in, out := input.(regInput), output.(regOutput)
		switch in.kind {
		case "get":
			if !out.found {
				return "get() -> none"
			}
			return fmt.Sprintf("get() -> %s", out.read)
		case "put":
			return fmt.Sprintf("put(%s) %s", in.value, out.outcome)
		default:
			return fmt.Sprintf("cas(%s -> %s) %s", in.expect, in.value, out.outcome)
		}
	},
	DescribeState: func(state interface{}) string {
		if state.(string) == absent {
			return "none"
		}
		return state.(string)
	},
}

// RegisterResult is the verdict on a register history.
type RegisterResult struct {
	Ops     int         `json:"ops"`
	Unknown int         `json:"unknown"`
	Ordered string      `json:"ordered"` // yes, no, or timeout
	Visual  string      `json:"visual,omitempty"`
	Stale   []StaleRead `json:"stale,omitempty"`  // reads that plainly saw an old value
	Ghosts  []Ghost     `json:"ghosts,omitempty"` // writes refused, but read later
	Twice   []Twice     `json:"twice,omitempty"`  // writes that took effect, were replaced, and took effect again
}

// Twice is a write sent once that took effect twice: its value was seen in
// place, a confirmed write of another value replaced it, and later its value
// was seen in place again, though nobody wrote it again. Its write was still
// waiting for an answer when the replacing write finished, so it was carried
// out a second time. When the second sighting is a confirmed cas, the store
// itself checked the value was current, so no stale read explains it.
type Twice struct {
	Key      string `json:"key"`
	Process  int    `json:"process"` // who wrote the value, once
	Value    string `json:"value"`
	Call     int64  `json:"call"`
	Return   int64  `json:"return"`
	By       int    `json:"by"`       // the process that saw or wrote the value in between
	Replaced string `json:"replaced"` // the value in place in between
	ByEnd    int64  `json:"by_end"`
	SeenBy   int    `json:"seen_by"`  // who saw it again
	SeenAt   int64  `json:"seen_at"`  // and when
	SeenHow  string `json:"seen_how"` // "read" or "cas"
}

// Twices finds writes that took effect twice: value A is seen in place,
// then another value B is in place (seen by a read or a cas, or written by
// a confirmed write that began after A was seen, or by a cas from A), then
// A is seen again, while A's one write was still waiting for its answer
// when B was in place. Values are unique, so A was carried out twice (or,
// when only a read saw it again, that read was stale).
func Twices(ops []history.Op) []Twice {
	type span struct {
		op      history.Op
		how     string // read, cas (a sighting), or write
		value   string
		fromCas bool // a cas whose expected value is the one asked about
	}
	writes := map[string][]history.Op{}
	sights := map[string][]span{}
	spans := map[string][]span{} // by key: every time some value was in place
	for _, op := range ops {
		k := op.Key + "\x00"
		if op.Kind == "put" || (op.Kind == "cas" && op.Outcome != history.Fail) {
			writes[k+op.Value] = append(writes[k+op.Value], op)
		}
		if op.Kind == "get" && op.Outcome == history.OK && op.Found {
			sp := span{op, "read", op.Read, false}
			sights[k+op.Read] = append(sights[k+op.Read], sp)
			spans[op.Key] = append(spans[op.Key], sp)
		}
		if op.Kind == "cas" && op.Outcome == history.OK {
			sp := span{op, "cas", op.Expect, false}
			sights[k+op.Expect] = append(sights[k+op.Expect], sp)
			spans[op.Key] = append(spans[op.Key], sp, span{op, "write", op.Value, true})
		}
		if op.Kind == "put" && op.Outcome == history.OK {
			spans[op.Key] = append(spans[op.Key], span{op, "write", op.Value, false})
		}
	}
	var out []Twice
	for kv, ws := range writes {
		if len(ws) != 1 || len(sights[kv]) == 0 {
			continue
		}
		w, sa := ws[0], sights[kv]
		var best *Twice
		for _, b := range spans[w.Key] {
			if b.value == w.Value || w.Return <= b.op.Call {
				continue // the same value, or A's write had its answer before B was in place
			}
			before := b.fromCas && b.op.Expect == w.Value
			for _, s1 := range sa {
				if s1.op.Return < b.op.Call {
					before = true
					break
				}
			}
			if !before {
				continue
			}
			for _, s2 := range sa {
				if s2.op.Call <= b.op.Return {
					continue
				}
				t := Twice{w.Key, w.Process, w.Value, w.Call, w.Return, b.op.Process, b.value, b.op.Return, s2.op.Process, s2.op.Call, s2.how}
				if best == nil || (t.SeenHow == "cas" && best.SeenHow != "cas") || (t.SeenHow == best.SeenHow && t.SeenAt < best.SeenAt) {
					best = &t
				}
			}
		}
		if best != nil {
			out = append(out, *best)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Call < out[j].Call })
	return out
}

// Ghost is a write the store answered with a refusal (a cas "not equal"),
// whose value was read afterwards: it happened although the client was
// told it did not.
type Ghost struct {
	Key     string `json:"key"`
	Process int    `json:"process"`
	Value   string `json:"value"`
	Call    int64  `json:"call"`
	Return  int64  `json:"return"`
	ReadBy  int    `json:"read_by"`
	ReadAt  int64  `json:"read_at"`
}

// Ghosts finds refused writes whose values were read.
func Ghosts(ops []history.Op) []Ghost {
	refused := map[string]history.Op{}
	for _, op := range ops {
		if op.Kind == "cas" && op.Outcome == history.Fail && op.Error == "" {
			refused[op.Key+"\x00"+op.Value] = op
		}
	}
	var out []Ghost
	seen := map[string]bool{}
	for _, r := range ops {
		if r.Kind != "get" || r.Outcome != history.OK || !r.Found {
			continue
		}
		k := r.Key + "\x00" + r.Read
		if w, ok := refused[k]; ok && !seen[k] {
			seen[k] = true
			out = append(out, Ghost{w.Key, w.Process, w.Value, w.Call, w.Return, r.Process, r.Call})
		}
	}
	return out
}

// StaleRead is a read that returned a value although another value was
// confirmed after it, and before the read began: no order explains it.
type StaleRead struct {
	Key      string `json:"key"`
	Process  int    `json:"process"`
	Got      string `json:"got"`
	ReadAt   int64  `json:"read_at"`   // ns into the history, call
	ReadEnd  int64  `json:"read_end"`  // and return
	Newer    string `json:"newer"`     // the value confirmed in between
	NewerEnd int64  `json:"newer_end"` // when its write returned
	OldEnd   int64  `json:"old_end"`   // when the value read was written
}

// StaleReads finds reads that saw a value already replaced by a confirmed
// write that began after it was written and ended before the read began.
// Values are unique, so each finding is a violation on its own; the full
// check may still find others this misses.
func StaleReads(ops []history.Op) []StaleRead {
	type w struct{ call, ret int64 }
	writes := map[string]map[string]w{}
	var byKey = map[string][]history.Op{}
	for _, op := range ops {
		if (op.Kind == "put" || op.Kind == "cas") && op.Outcome == history.OK {
			if writes[op.Key] == nil {
				writes[op.Key] = map[string]w{}
			}
			writes[op.Key][op.Value] = w{op.Call, op.Return}
			byKey[op.Key] = append(byKey[op.Key], op)
		}
	}
	var out []StaleRead
	for _, r := range ops {
		if r.Kind != "get" || r.Outcome != history.OK || !r.Found {
			continue
		}
		old, ok := writes[r.Key][r.Read]
		if !ok {
			continue
		}
		for _, n := range byKey[r.Key] {
			if n.Value != r.Read && n.Call > old.ret && n.Return < r.Call {
				out = append(out, StaleRead{r.Key, r.Process, r.Read, r.Call, r.Return, n.Value, n.Return, old.ret})
				break
			}
		}
	}
	return out
}

// Register checks that a register history fits one order. When it does not,
// and visual is set, a picture of the problem is written there.
func Register(ops []history.Op, limit time.Duration, visual string) (RegisterResult, error) {
	var pops, pruned []porcupine.Operation
	res := RegisterResult{}
	// Values someone saw: read, or expected by a cas. A write with no
	// answer whose value nobody saw can be left out of a first, quicker
	// check: leaving it out only takes away orders (it could anyway come
	// last), so if what is left fits one order, the whole history does.
	seen := map[string]bool{}
	for _, op := range ops {
		if op.Found && op.Outcome == history.OK {
			seen[op.Key+"\x00"+op.Read] = true
		}
		if op.Kind == "cas" {
			seen[op.Key+"\x00"+op.Expect] = true
		}
	}
	for _, op := range ops {
		switch op.Kind {
		case "get", "put", "cas":
		default:
			continue
		}
		if op.Outcome == history.Fail && (op.Kind != "cas" || op.Error != "") {
			// A failed get or put had no effect. A cas that failed with an
			// error (the request never reached the store) had none either,
			// and says nothing about the value; only a cas the store
			// answered with "not equal", which carries no error, does.
			continue
		}
		ret := op.Return
		if op.Outcome == history.Unknown {
			ret = math.MaxInt64 // it may take effect at any time from its call on
			res.Unknown++
		}
		po := porcupine.Operation{
			ClientId: op.Process,
			Input:    regInput{op.Kind, op.Key, op.Value, op.Expect},
			Call:     op.Call,
			Output:   regOutput{op.Outcome, op.Found, op.Read},
			Return:   ret,
		}
		pops = append(pops, po)
		if op.Outcome != history.Unknown || op.Kind == "get" || seen[op.Key+"\x00"+op.Value] {
			pruned = append(pruned, po)
		}
	}
	res.Ops = len(pops)
	st, gh, tw := StaleReads(ops), Ghosts(ops), Twices(ops)
	if len(st) > 0 || len(gh) > 0 || len(tw) > 0 {
		res.Ordered, res.Stale, res.Ghosts, res.Twice = "no", st, gh, tw
		return res, nil
	}
	if len(pruned) < len(pops) {
		start := time.Now()
		if r, _ := porcupine.CheckOperationsVerbose(registerModel, pruned, limit/2); r == porcupine.Ok {
			res.Ordered = "yes"
			return res, nil
		}
		limit -= time.Since(start)
	}
	result, info := porcupine.CheckOperationsVerbose(registerModel, pops, limit)
	switch result {
	case porcupine.Ok:
		res.Ordered = "yes"
	case porcupine.Illegal:
		res.Ordered = "no"
		if visual != "" {
			f, err := os.Create(visual)
			if err == nil {
				porcupine.Visualize(registerModel, info, f)
				f.Close()
				res.Visual = visual
			}
		}
	default:
		res.Ordered = "timeout"
	}
	return res, nil
}

// LockSetResult is the verdict on a lock-workload history.
type LockSetResult struct {
	Confirmed  int      `json:"confirmed"`  // adds the cluster confirmed
	Unknown    int      `json:"unknown"`    // adds with no answer
	Lost       int      `json:"lost"`       // confirmed adds missing from the final set
	LostShare  float64  `json:"lost_share"` // lost / confirmed
	Unexpected int      `json:"unexpected"` // elements in the set nobody added
	Overlaps   int      `json:"overlaps"`   // times two processes held the lock at once
	LostSample []string `json:"lost_sample,omitempty"`
	FinalRead  bool     `json:"final_read"`
}

// LockSet counts confirmed elements missing from the final read, and times
// two processes believed they held the lock at the same moment.
func LockSet(ops []history.Op) LockSetResult {
	res := LockSetResult{}
	attempted := map[string]bool{}
	confirmed := map[string]bool{}
	var final []string
	type hold struct {
		p        int
		from, to int64
	}
	var holds []hold
	for _, op := range ops {
		switch op.Kind {
		case "add":
			attempted[op.Value] = true
			switch op.Outcome {
			case history.OK:
				confirmed[op.Value] = true
				res.Confirmed++
			case history.Unknown:
				res.Unknown++
			}
		case "read-set":
			if op.Outcome == history.OK {
				res.FinalRead = true
				final = workload.Elements(op.Read)
			}
		case "hold":
			holds = append(holds, hold{op.Process, op.Call, op.Return})
		}
	}
	in := map[string]bool{}
	for _, e := range final {
		in[e] = true
		if !attempted[e] {
			res.Unexpected++
		}
	}
	var lost []string
	for e := range confirmed {
		if !in[e] {
			lost = append(lost, e)
		}
	}
	sort.Strings(lost)
	res.Lost = len(lost)
	if len(lost) > 10 {
		lost = lost[:10]
	}
	res.LostSample = lost
	if res.Confirmed > 0 {
		res.LostShare = float64(res.Lost) / float64(res.Confirmed)
	}
	sort.Slice(holds, func(i, j int) bool { return holds[i].from < holds[j].from })
	var end int64 = math.MinInt64
	endP := -1
	for _, h := range holds {
		if h.from < end && h.p != endP {
			res.Overlaps++
		}
		if h.to > end {
			end, endP = h.to, h.p
		}
	}
	return res
}

// Summary is a one-line verdict.
func (r LockSetResult) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d confirmed adds, %d lost (%.1f%%), %d overlapping holds", r.Confirmed, r.Lost, 100*r.LostShare, r.Overlaps)
	if !r.FinalRead {
		b.WriteString(", no final read")
	}
	return b.String()
}
