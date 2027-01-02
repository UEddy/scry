package main

import (
	"encoding/json"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

// schedMode is how the scheduler treats inter-machine frames after a cut.
type schedMode int

const (
	schedOff    schedMode = iota // normal mode: nothing paced, nothing recorded
	schedRecord                  // record one copy's frame timeline, to replay later
	schedReplay                  // pace this copy's frames onto a recorded timeline
)

// schedLeft records where a copy stopped matching the recorded timeline on one
// link: the frame it left at, how long after the cut released, and why.
type schedLeft struct {
	Frame int    `json:"frame"`
	MS    int64  `json:"ms"`
	Why   string `json:"why"` // "ahead", "behind", or "ran_out"
}

// A sched records or replays the order and timing of the inter-machine frames
// a relay carries after a cut, so that copies of one moment drift apart more
// slowly. It paces only the traffic the relay already carries between
// machines; it does not touch scheduling or randomness inside a machine, so it
// narrows drift, it does not remove it, and it never claims an exact replay.
//
// In replay a frame is held at most cap waiting for its turn. A copy that
// reaches a frame more than cap ahead of the recorded time, or falls more than
// cap behind it, or runs past the end of the recorded timeline, has left the
// schedule on that link: the relay records where and when, and that link's
// traffic then flows freely. This is the deadlock guard — no frame is ever
// held longer than cap — and the record of where copies diverge is the
// measurement the schedule is built to produce.
type sched struct {
	mode schedMode
	cap  time.Duration

	mu     sync.Mutex
	start  time.Time
	times  map[string][]int64
	cursor map[string]int
	left   map[string]schedLeft
}

func newSched(mode schedMode, cap time.Duration) *sched {
	return &sched{
		mode:   mode,
		cap:    cap,
		times:  map[string][]int64{},
		cursor: map[string]int{},
		left:   map[string]schedLeft{},
	}
}

// begin marks the moment the cut released; all frame times are measured from
// it. Call it once, when the relay lets traffic flow after a cut.
func (s *sched) begin(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.start = now
	s.cursor = map[string]int{}
	s.left = map[string]schedLeft{}
	if s.mode == schedRecord {
		s.times = map[string][]int64{}
	}
}

// onFrame is called for each inter-machine data frame about to go to the peer,
// keyed by the link it belongs to. It returns how long to hold the frame for
// its turn (zero means send at once) and whether the copy has left the
// schedule on this link (after which that link's frames always flow freely).
// In record and off modes it never holds and never reports a leave.
func (s *sched) onFrame(id string, now time.Time) (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.start.IsZero() {
		// Not released yet: frames before the cut releases are not part of
		// the post-cut timeline, so they are neither recorded nor paced.
		return 0, false
	}
	since := now.Sub(s.start).Milliseconds()
	switch s.mode {
	case schedRecord:
		s.times[id] = append(s.times[id], since)
		return 0, false
	case schedReplay:
		if _, gone := s.left[id]; gone {
			return 0, true
		}
		seq := s.times[id]
		i := s.cursor[id]
		if i >= len(seq) {
			s.left[id] = schedLeft{Frame: i, MS: since, Why: "ran_out"}
			return 0, true
		}
		s.cursor[id] = i + 1
		wait := seq[i] - since // >0: copy is ahead of its turn; <0: behind
		capMS := s.cap.Milliseconds()
		if wait > capMS {
			// Too far ahead to reach its turn within the limit: hold the
			// limit, then let it go and record the leave.
			s.left[id] = schedLeft{Frame: i, MS: since, Why: "ahead"}
			return s.cap, true
		}
		if wait < -capMS {
			// Too far behind to be on the timeline any more.
			s.left[id] = schedLeft{Frame: i, MS: since, Why: "behind"}
			return 0, true
		}
		if wait <= 0 {
			return 0, false
		}
		return time.Duration(wait) * time.Millisecond, false
	default:
		return 0, false
	}
}

// schedule is the recorded timeline, for saving and loading between copies.
type schedule struct {
	Times map[string][]int64 `json:"times"`
}

// save writes the recorded timeline as JSON. Call it after a record run.
func (s *sched) save(path string) error {
	s.mu.Lock()
	out := schedule{Times: map[string][]int64{}}
	for k, v := range s.times {
		out.Times[k] = append([]int64(nil), v...)
	}
	s.mu.Unlock()
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// load reads a recorded timeline to replay. Call it before a replay run.
func (s *sched) load(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var in schedule
	if err := json.Unmarshal(b, &in); err != nil {
		return err
	}
	s.mu.Lock()
	s.times = in.Times
	if s.times == nil {
		s.times = map[string][]int64{}
	}
	s.mu.Unlock()
	return nil
}

// stayed reports, per link, the frame index at which the copy left the
// recorded timeline; a link that never left is reported at the full length of
// its recorded timeline. This is the "how long did copies stay in step"
// measurement.
func (s *sched) stayed() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int{}
	for id, seq := range s.times {
		if l, gone := s.left[id]; gone {
			out[id] = l.Frame
		} else {
			out[id] = len(seq)
		}
	}
	return out
}

// inStep is the fraction of recorded frames, across all links, that were still
// on the timeline (0 to 1). 1 means every copy held the whole schedule; a value
// near 0 means copies left almost at once.
func (s *sched) inStep() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var kept, total int
	for id, seq := range s.times {
		total += len(seq)
		if l, gone := s.left[id]; gone {
			kept += l.Frame
		} else {
			kept += len(seq)
		}
	}
	if total == 0 {
		return 0
	}
	return float64(kept) / float64(total)
}

// leaves lists where each link left the schedule, sorted by link id, for
// reporting a replay run.
func (s *sched) leaves() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.left))
	for id := range s.left {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		l := s.left[id]
		out = append(out, id+" left at frame "+strconv.Itoa(l.Frame)+" ("+l.Why+", "+strconv.FormatInt(l.MS, 10)+"ms)")
	}
	return out
}
