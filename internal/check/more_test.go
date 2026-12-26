package check

import (
	"strings"
	"testing"
	"time"

	"github.com/UEddy/scry/internal/history"
)

func TestReadDuringTheNewerWriteIsNotStale(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 1, 2),
		op(1, "put", "k", "b", "", "", false, history.OK, 3, 8),
		op(2, "get", "k", "", "", "a", true, history.OK, 5, 6),
	}
	if s := StaleReads(h); len(s) != 0 {
		t.Fatalf("%+v", s)
	}
	if r, _ := Register(h, time.Second, ""); r.Ordered != "yes" {
		t.Fatalf("%+v", r)
	}
}

func TestReadPastAnUnconfirmedWriteIsNotStale(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 1, 2),
		op(1, "put", "k", "b", "", "", false, history.Unknown, 3, 4),
		op(2, "get", "k", "", "", "a", true, history.OK, 5, 6),
	}
	if s := StaleReads(h); len(s) != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestStaleReadOnOneKeyOnly(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k1", "a", "", "", false, history.OK, 1, 2),
		op(1, "put", "k2", "b", "", "", false, history.OK, 3, 4),
		op(2, "get", "k1", "", "", "a", true, history.OK, 5, 6),
	}
	if s := StaleReads(h); len(s) != 0 {
		t.Fatalf("a write to another key made a read stale: %+v", s)
	}
}

func TestRefusedCasNeverSeenIsNoGhost(t *testing.T) {
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 1, 2),
		op(1, "cas", "k", "b", "x", "", false, history.Fail, 3, 4),
		op(2, "get", "k", "", "", "a", true, history.OK, 5, 6),
	}
	if g := Ghosts(h); len(g) != 0 {
		t.Fatalf("%+v", g)
	}
}

// A cas that failed to leave the client (connection refused) is recorded
// with its error; its value cannot be seen, so it is not looked for.
func TestCasNeverSentIsNotLookedFor(t *testing.T) {
	h := []history.Op{
		{Process: 1, Kind: "cas", Key: "k", Value: "b", Expect: "a", Outcome: history.Fail, Error: "connect: connection refused", Call: 3, Return: 4},
	}
	if g := Ghosts(h); len(g) != 0 {
		t.Fatalf("%+v", g)
	}
}

func TestTwiceNeedsTheFirstWriteStillUnanswered(t *testing.T) {
	// a confirmed before b began: a seen again after b is a stale read,
	// not a write taking effect twice.
	h := []history.Op{
		op(0, "put", "k", "a", "", "", false, history.OK, 1, 2),
		op(1, "get", "k", "", "", "a", true, history.OK, 3, 4),
		op(2, "put", "k", "b", "", "", false, history.OK, 5, 6),
		op(1, "get", "k", "", "", "b", true, history.OK, 7, 8),
		op(1, "get", "k", "", "", "a", true, history.OK, 9, 10),
	}
	if tw := Twices(h); len(tw) != 0 {
		t.Fatalf("%+v", tw)
	}
	if s := StaleReads(h); len(s) == 0 {
		t.Fatal("the read of a after b is stale")
	}
}

func TestLockSetSummary(t *testing.T) {
	r := LockSetResult{Confirmed: 200, Lost: 3, LostShare: 0.015, Overlaps: 2}
	if s := r.Summary(); s != "200 confirmed adds, 3 lost (1.5%), 2 overlapping holds, no final read" {
		t.Fatal(s)
	}
	r.FinalRead = true
	if strings.Contains(r.Summary(), "final") {
		t.Fatal(r.Summary())
	}
}
