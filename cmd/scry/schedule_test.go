package main

import (
	"path/filepath"
	"testing"
	"time"
)

// at returns a time n ms after a fixed base, so tests drive the clock by hand.
var schedBase = time.Unix(1_700_000_000, 0)

func at(ms int64) time.Time { return schedBase.Add(time.Duration(ms) * time.Millisecond) }

// record a made-up timeline: two links, a few frames each, at known times.
func recordSample(t *testing.T) *sched {
	t.Helper()
	s := newSched(schedRecord, 200*time.Millisecond)
	s.begin(at(0))
	// link a: frames at 10, 60, 120 ms
	for _, ms := range []int64{10, 60, 120} {
		if d, left := s.onFrame("a", at(ms)); d != 0 || left {
			t.Fatalf("record should never hold or leave, got %v %v", d, left)
		}
	}
	// link b: frames at 30, 90 ms
	for _, ms := range []int64{30, 90} {
		s.onFrame("b", at(ms))
	}
	return s
}

func TestRecordTimeline(t *testing.T) {
	s := recordSample(t)
	if got := s.times["a"]; len(got) != 3 || got[0] != 10 || got[2] != 120 {
		t.Fatalf("link a timeline wrong: %v", got)
	}
	if got := s.times["b"]; len(got) != 2 || got[1] != 90 {
		t.Fatalf("link b timeline wrong: %v", got)
	}
}

// A copy that reaches each frame exactly when the reference did needs no hold
// and never leaves.
func TestReplayIdenticalStaysInStep(t *testing.T) {
	ref := recordSample(t)
	rep := newSched(schedReplay, 200*time.Millisecond)
	rep.times = ref.times
	rep.begin(at(0))
	for _, ms := range []int64{10, 60, 120} {
		d, left := rep.onFrame("a", at(ms))
		if d != 0 || left {
			t.Fatalf("a at %dms: want send-now in-step, got hold %v left %v", ms, d, left)
		}
	}
	for _, ms := range []int64{30, 90} {
		if d, left := rep.onFrame("b", at(ms)); d != 0 || left {
			t.Fatalf("b at %dms: got hold %v left %v", ms, d, left)
		}
	}
	if s := rep.inStep(); s != 1 {
		t.Fatalf("inStep want 1, got %v", s)
	}
}

// A copy that runs a little ahead is held for its turn and stays in step; the
// hold is exactly the gap to the recorded time and never exceeds cap.
func TestReplayAheadIsHeldNotDropped(t *testing.T) {
	ref := recordSample(t)
	rep := newSched(schedReplay, 200*time.Millisecond)
	rep.times = ref.times
	rep.begin(at(0))
	// reference had a's first frame at 10ms; this copy reaches it at 2ms.
	d, left := rep.onFrame("a", at(2))
	if left {
		t.Fatalf("a first frame should not leave, it is only 8ms ahead")
	}
	if want := 8 * time.Millisecond; d != want {
		t.Fatalf("hold want %v (pace to 10ms), got %v", want, d)
	}
	// second frame recorded at 60ms, copy reaches it at 55ms -> hold 5ms.
	if d, _ := rep.onFrame("a", at(55)); d != 5*time.Millisecond {
		t.Fatalf("second frame hold want 5ms, got %v", d)
	}
	if len(rep.left) != 0 {
		t.Fatalf("no link should have left: %v", rep.leaves())
	}
}

// A copy so far ahead it cannot reach its turn within cap is held the cap, then
// leaves the schedule, and its later frames flow freely.
func TestReplayTooFarAheadLeaves(t *testing.T) {
	ref := recordSample(t)
	rep := newSched(schedReplay, 200*time.Millisecond)
	rep.times = ref.times
	rep.begin(at(0))
	// a's third frame is recorded at 120ms. If the copy blazes to it at 1ms,
	// that is 119ms early, under cap=200 -> still held, not a leave.
	rep.onFrame("a", at(1)) // frame 0, 9ms early: held
	rep.onFrame("a", at(2)) // frame 1 (recorded 60ms): 58ms early, held
	// Now make a copy that is >cap ahead on the first frame of link c.
	rep.times["c"] = []int64{500}
	d, left := rep.onFrame("c", at(100)) // recorded 500, now 100 -> 400ms early > cap
	if !left {
		t.Fatalf("c should leave: 400ms ahead exceeds cap")
	}
	if d != 200*time.Millisecond {
		t.Fatalf("leaving-ahead frame should be held the cap (200ms), got %v", d)
	}
	if rep.left["c"].Why != "ahead" || rep.left["c"].Frame != 0 {
		t.Fatalf("c leave wrong: %+v", rep.left["c"])
	}
	// after leaving, c flows freely
	if d, left := rep.onFrame("c", at(120)); d != 0 || !left {
		t.Fatalf("c after leaving should flow freely, got %v %v", d, left)
	}
}

// A copy that falls more than cap behind leaves the schedule.
func TestReplayTooFarBehindLeaves(t *testing.T) {
	s := newSched(schedReplay, 200*time.Millisecond)
	s.times = map[string][]int64{"a": {10, 1000}}
	s.begin(at(0))
	s.onFrame("a", at(10)) // frame 0 on time
	// frame 1 recorded at 1000ms; copy only reaches it at 1300ms -> 300ms late > cap
	d, left := s.onFrame("a", at(1300))
	if !left || d != 0 {
		t.Fatalf("300ms behind should leave and send now, got hold %v left %v", d, left)
	}
	if s.left["a"].Why != "behind" {
		t.Fatalf("want behind, got %q", s.left["a"].Why)
	}
}

// A copy with more frames than the recorded timeline runs out and leaves.
func TestReplayRanOut(t *testing.T) {
	s := newSched(schedReplay, 200*time.Millisecond)
	s.times = map[string][]int64{"a": {10}}
	s.begin(at(0))
	s.onFrame("a", at(10)) // the one recorded frame
	d, left := s.onFrame("a", at(20))
	if !left || d != 0 {
		t.Fatalf("past the timeline should leave and flow, got %v %v", d, left)
	}
	if s.left["a"].Why != "ran_out" || s.left["a"].Frame != 1 {
		t.Fatalf("ran_out wrong: %+v", s.left["a"])
	}
}

// Off mode never holds, never records, never leaves.
func TestOffModeInert(t *testing.T) {
	s := newSched(schedOff, 200*time.Millisecond)
	s.begin(at(0))
	if d, left := s.onFrame("a", at(10)); d != 0 || left {
		t.Fatalf("off mode should be inert, got %v %v", d, left)
	}
	if len(s.times) != 0 {
		t.Fatalf("off mode should record nothing, got %v", s.times)
	}
}

// inStep and stayed summarise a partly-diverged replay for the measurement.
func TestStayedAndInStep(t *testing.T) {
	s := newSched(schedReplay, 50*time.Millisecond)
	// a: 4 frames; copy holds 2 then bolts far ahead on the 3rd.
	// b: 2 frames; copy holds both.
	s.times = map[string][]int64{"a": {100, 200, 900, 1000}, "b": {50, 150}}
	s.begin(at(0))
	s.onFrame("a", at(100)) // 0 on time
	s.onFrame("a", at(170)) // 1: 30ms early, under cap -> held
	s.onFrame("a", at(100)) // 2: recorded 900, now 100 -> 800ms early > cap -> leave at frame 2
	s.onFrame("b", at(50))  // 0
	s.onFrame("b", at(150)) // 1
	st := s.stayed()
	if st["a"] != 2 {
		t.Fatalf("a should have stayed through 2 frames, got %d", st["a"])
	}
	if st["b"] != 2 {
		t.Fatalf("b never left, should report full length 2, got %d", st["b"])
	}
	// total recorded frames = 4 + 2 = 6; kept = 2 (a) + 2 (b) = 4
	if got := s.inStep(); got < 0.66 || got > 0.67 {
		t.Fatalf("inStep want ~0.667, got %v", got)
	}
}

// save then load round-trips the timeline so a reference copy can hand it to
// replay copies.
func TestSaveLoadRoundTrip(t *testing.T) {
	ref := recordSample(t)
	path := filepath.Join(t.TempDir(), "schedule.json")
	if err := ref.save(path); err != nil {
		t.Fatal(err)
	}
	rep := newSched(schedReplay, 200*time.Millisecond)
	if err := rep.load(path); err != nil {
		t.Fatal(err)
	}
	if len(rep.times["a"]) != 3 || rep.times["a"][2] != 120 || rep.times["b"][0] != 30 {
		t.Fatalf("loaded timeline wrong: %v", rep.times)
	}
}
