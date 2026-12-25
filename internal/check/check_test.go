package check

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/UEddy/scry/internal/history"
)

func op(p int, kind, key, val, expect, read string, found bool, outcome string, call, ret int64) history.Op {
	return history.Op{Process: p, Kind: kind, Key: key, Value: val, Expect: expect, Read: read, Found: found, Outcome: outcome, Call: call, Return: ret}
}

func TestRegisterAcceptsAnOrderedHistory(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 0, 10),
		op(1, "get", "k", "", "", "a", true, history.OK, 11, 20),
		op(0, "cas", "k", "b", "a", "", false, history.OK, 21, 30),
		op(1, "cas", "k", "c", "a", "", false, history.Fail, 31, 40),
		op(1, "get", "k", "", "", "b", true, history.OK, 41, 50),
	}
	r, _ := Register(h, time.Second, "")
	if r.Ordered != "yes" {
		t.Fatalf("got %q, want yes", r.Ordered)
	}
}

func TestRegisterCatchesALostWrite(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 0, 10),
		op(0, "put", "k", "b", "", "", false, history.OK, 11, 20),
		op(1, "get", "k", "", "", "a", true, history.OK, 21, 30), // b was confirmed first
	}
	r, _ := Register(h, time.Second, "")
	if r.Ordered != "no" {
		t.Fatalf("got %q, want no", r.Ordered)
	}
}

func TestRegisterLetsAnUnknownWriteLandLate(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 0, 10),
		op(1, "put", "k", "b", "", "", false, history.Unknown, 11, 12),
		op(0, "get", "k", "", "", "a", true, history.OK, 20, 30),
		op(0, "get", "k", "", "", "b", true, history.OK, 40, 50),
	}
	r, _ := Register(h, time.Second, "")
	if r.Ordered != "yes" || r.Unknown != 1 {
		t.Fatalf("got %+v", r)
	}
}

func TestLockSetCountsLostConfirmedAdds(t *testing.T) {
	h := []history.Op{
		{Process: 0, Kind: "add", Value: "0.0", Outcome: history.OK, Call: 0, Return: 5},
		{Process: 0, Kind: "hold", Outcome: history.OK, Call: 0, Return: 5},
		{Process: 1, Kind: "add", Value: "1.0", Outcome: history.OK, Call: 3, Return: 8},
		{Process: 1, Kind: "hold", Outcome: history.OK, Call: 3, Return: 8},
		{Process: 2, Kind: "add", Value: "2.0", Outcome: history.Unknown, Call: 9, Return: math.MaxInt64},
		{Process: -1, Kind: "read-set", Read: "1.0", Found: true, Outcome: history.OK, Call: 100, Return: 110},
	}
	r := LockSet(h)
	if r.Confirmed != 2 || r.Lost != 1 || r.Unknown != 1 || r.Overlaps != 1 || !r.FinalRead {
		t.Fatalf("got %+v", r)
	}
	if r.LostSample[0] != "0.0" {
		t.Fatalf("lost %v, want 0.0", r.LostSample)
	}
}

func TestLockSetFlagsElementsNobodyAdded(t *testing.T) {
	h := []history.Op{
		{Process: -1, Kind: "read-set", Read: "9.9", Found: true, Outcome: history.OK},
	}
	if r := LockSet(h); r.Unexpected != 1 {
		t.Fatalf("got %+v", r)
	}
}

func TestRegisterIgnoresACasThatNeverArrived(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 1, 2),
		{Process: 1, Kind: "cas", Key: "k", Value: "b", Expect: "a", Outcome: history.Fail, Error: "connection refused", Call: 3, Return: 4},
		op(0, "get", "k", "", "", "a", true, history.OK, 5, 6),
	}
	r, err := Register(h, time.Minute, "")
	if err != nil || r.Ordered != "yes" {
		t.Fatalf("ordered = %q (%v), want yes", r.Ordered, err)
	}
}

func TestRegisterSetsAsideUnseenUnknownWrites(t *testing.T) {
	var h []history.Op
	h = append(h, op(0, "put", "k", "a", "", "", false, history.OK, 1, 2))
	for i := 0; i < 200; i++ {
		h = append(h, op(1+i%5, "put", "k", fmt.Sprint("u", i), "", "", false, history.Unknown, int64(3+i), int64(4+i)))
	}
	h = append(h, op(9, "get", "k", "", "", "a", true, history.OK, 500, 501))
	r, err := Register(h, 10*time.Second, "")
	if err != nil || r.Ordered != "yes" {
		t.Fatalf("ordered = %q (%v), want yes", r.Ordered, err)
	}
	// A get that sees a value nobody wrote is still caught.
	h = append(h, op(9, "get", "k", "", "", "zz", true, history.OK, 600, 601))
	if r, _ := Register(h, 10*time.Second, ""); r.Ordered == "yes" {
		t.Fatalf("a read of a value nobody wrote passed")
	}
}

func TestStaleReadIsNamed(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 1, 2),
		op(1, "put", "k", "b", "", "", false, history.OK, 3, 4),
		op(2, "get", "k", "", "", "a", true, history.OK, 5, 6),
	}
	r, _ := Register(h, time.Second, "")
	if r.Ordered != "no" || len(r.Stale) != 1 || r.Stale[0].Newer != "b" {
		t.Fatalf("got %+v", r)
	}
}

func TestGhostWriteIsNamed(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 1, 2),
		op(1, "cas", "k", "b", "a", "", false, history.Fail, 3, 10),
		op(2, "get", "k", "", "", "b", true, history.OK, 5, 6),
	}
	r, _ := Register(h, time.Second, "")
	if r.Ordered != "no" || len(r.Ghosts) != 1 || r.Ghosts[0].Value != "b" {
		t.Fatalf("got %+v", r)
	}
}

func TestWriteTakingEffectTwiceIsNamed(t *testing.T) {
	ops := []history.Op{
		{Process: 1, Kind: "put", Key: "k", Value: "a", Outcome: history.OK, Call: 10, Return: 90},
		{Process: 2, Kind: "cas", Key: "k", Expect: "a", Value: "b", Outcome: history.OK, Call: 40, Return: 50},
		{Process: 3, Kind: "get", Key: "k", Read: "a", Found: true, Outcome: history.OK, Call: 95, Return: 99},
	}
	tw := Twices(ops)
	if len(tw) != 1 || tw[0].Value != "a" || tw[0].By != 2 || tw[0].SeenBy != 3 || tw[0].SeenHow != "read" {
		t.Fatalf("got %+v", tw)
	}
	r, _ := Register(ops, time.Second, "")
	if r.Ordered != "no" || len(r.Twice) != 1 {
		t.Fatalf("got %+v", r)
	}
	// The same, but the put had its answer before the cas: a plain stale
	// read, not a write done twice.
	ops[0].Return = 30
	if tw := Twices(ops); len(tw) != 0 {
		t.Fatalf("got %+v", tw)
	}
}

func TestWriteTakingEffectTwiceSeenByACas(t *testing.T) {
	ops := []history.Op{
		{Process: 1, Kind: "put", Key: "k", Value: "a", Outcome: history.OK, Call: 10, Return: 90},
		{Process: 2, Kind: "get", Key: "k", Read: "a", Found: true, Outcome: history.OK, Call: 20, Return: 25},
		{Process: 3, Kind: "put", Key: "k", Value: "b", Outcome: history.OK, Call: 30, Return: 40},
		{Process: 4, Kind: "cas", Key: "k", Expect: "a", Value: "c", Outcome: history.OK, Call: 95, Return: 99},
	}
	tw := Twices(ops)
	if len(tw) != 1 || tw[0].SeenHow != "cas" || tw[0].Replaced != "b" {
		t.Fatalf("got %+v", tw)
	}
}

func TestWriteTakingEffectTwiceSeenByReadsAlone(t *testing.T) {
	ops := []history.Op{
		{Process: 1, Kind: "put", Key: "k", Value: "a", Outcome: history.OK, Call: 10, Return: 90},
		{Process: 2, Kind: "put", Key: "k", Value: "b", Outcome: history.OK, Call: 5, Return: 30},
		{Process: 3, Kind: "get", Key: "k", Read: "a", Found: true, Outcome: history.OK, Call: 20, Return: 40},
		{Process: 4, Kind: "get", Key: "k", Read: "b", Found: true, Outcome: history.OK, Call: 50, Return: 60},
		{Process: 3, Kind: "get", Key: "k", Read: "a", Found: true, Outcome: history.OK, Call: 95, Return: 99},
	}
	if tw := Twices(ops); len(tw) != 1 || tw[0].Value != "a" || tw[0].Replaced != "b" {
		t.Fatalf("got %+v", tw)
	}
	r, _ := Register(ops, time.Second, "")
	if r.Ordered != "no" {
		t.Fatalf("got %+v", r)
	}
	// If a's write had its answer before b was seen, it is a stale read, not this.
	ops[0].Return = 45
	if tw := Twices(ops); len(tw) != 0 {
		t.Fatalf("got %+v", tw)
	}
}
