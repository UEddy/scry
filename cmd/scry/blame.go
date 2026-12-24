package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/UEddy/scry/internal/cluster"
	"github.com/UEddy/scry/internal/fault"
)

// blameResult says which of a broken copy's faults broke it, and when such
// a fault has to land to break it, found by starting copies again from the
// same cut with only some of the faults, or with the guilty fault moved.
type blameResult struct {
	Of      int          `json:"of"`
	Faults  []fault.Step `json:"faults"`  // all the faults of the broken copy
	Guilty  []fault.Step `json:"guilty"`  // a smallest set of them that still breaks
	Tests   []blameTest  `json:"tests"`   // every set and shift tried
	Members []blameTest  `json:"members"` // the guilty fault on each other member
	Window  *window      `json:"window"`  // when the one guilty fault has to start
	Shorter *window      `json:"shorter"` // how short it may be and still break
	Copies  int          `json:"copies"`  // copies run to find this
	Control *blameTest   `json:"control"` // the same cut with no fault: how often it breaks anyway

	breaks func(int) bool
}

type blameTest struct {
	What   string `json:"what"`
	Runs   int    `json:"runs"`
	Broken int    `json:"broken"`
}

type window struct {
	Tried []blameTest `json:"tried"`
	From  int64       `json:"from_ms"` // earliest start (or shortest length) that broke
	To    int64       `json:"to_ms"`   // latest start (or longest length) that broke
	Found bool        `json:"found"`
}

func describe(s []fault.Step) string {
	var p []string
	for _, x := range s {
		p = append(p, fmt.Sprintf("%s %s at %.1fs for %.1fs", x.Kind, x.Member, float64(x.AtMS)/1000, float64(x.ForMS)/1000))
	}
	if len(p) == 0 {
		return "no fault"
	}
	return strings.Join(p, ", ")
}

// wilson is the 95% interval of a share k of n.
func wilson(k, n int) (float64, float64) {
	if n == 0 {
		return 0, 1
	}
	z, p, nn := 1.96, float64(k)/float64(n), float64(n)
	c := (p + z*z/(2*nn)) / (1 + z*z/nn)
	h := z * math.Sqrt(p*(1-p)/nn+z*z/(4*nn*nn)) / (1 + z*z/nn)
	return math.Max(0, c-h), math.Min(1, c+h)
}

func (t blameTest) String() string {
	lo, hi := wilson(t.Broken, t.Runs)
	return fmt.Sprintf("%d of %d broken (%.0f to %.0f%%)  %s", t.Broken, t.Runs, lo*100, hi*100, t.What)
}

// blame runs ddmin over the faults, then moves and shortens the guilty
// fault when one alone is enough. try runs `runs` copies with the script
// and returns how many broke.
func blame(of copyRun, runs int, try func(script []fault.Step, runs int) int) blameResult {
	b := blameResult{Of: of.Copy, Faults: fault.Steps(of.Events, of.Plan.For)}
	// Copies of one point drift apart, and some break with no fault at
	// all. So a set of faults counts as breaking it only when it breaks
	// clearly more copies than no fault does (Fisher's exact test, one
	// sided, p < 0.1), with the no-fault rate taken from twice the copies.
	base := try(nil, 2*runs)
	control := blameTest{What: "no fault", Runs: 2 * runs, Broken: base}
	b.Tests = append(b.Tests, control)
	b.Copies += 2 * runs
	b.Control = &control
	fmt.Printf("blame of copy %d: %s\n", of.Copy, control)
	breaks := func(k int) bool { return k > 0 && fisherGreater(k, runs, base, 2*runs) < 0.1 }
	test := func(s []fault.Step, what string) bool {
		k := try(s, runs)
		t := blameTest{What: what, Runs: runs, Broken: k}
		b.Tests = append(b.Tests, t)
		b.Copies += runs
		fmt.Printf("blame of copy %d: %s\n", of.Copy, t)
		return breaks(k)
	}
	b.breaks = breaks
	if test(b.Faults, "all its faults: "+describe(b.Faults)) {
		b.Guilty = ddmin(b.Faults, func(s []fault.Step) bool { return test(s, describe(s)) })
	} else {
		return b
	}
	if len(b.Guilty) != 1 {
		return b
	}
	g := b.Guilty[0]
	// On which member must it land?
	for _, m := range []string{"n1", "n2", "n3"} {
		if m == g.Member {
			continue
		}
		s := g
		s.Member = m
		k := try([]fault.Step{s}, runs)
		t := blameTest{What: describe([]fault.Step{s}), Runs: runs, Broken: k}
		b.Members = append(b.Members, t)
		b.Copies += runs
		fmt.Printf("blame of copy %d: other member: %s\n", of.Copy, t)
	}
	// When must it start? Move it earlier and later, keeping its length.
	w := &window{}
	for _, off := range []int64{-4000, -2000, -1000, 1000, 2000, 4000} {
		s := g
		s.AtMS += off
		if s.AtMS < 0 {
			continue
		}
		k := try([]fault.Step{s}, runs)
		t := blameTest{What: describe([]fault.Step{s}), Runs: runs, Broken: k}
		w.Tried = append(w.Tried, t)
		b.Copies += runs
		fmt.Printf("blame of copy %d: moved: %s\n", of.Copy, t)
	}
	w.Tried = append(w.Tried, blameTest{What: describe([]fault.Step{g}), Runs: runs, Broken: runs})
	sort.Slice(w.Tried, func(i, j int) bool { return w.Tried[i].What < w.Tried[j].What })
	w.From, w.To, w.Found = spanOf(g, w.Tried, breaks)
	b.Window = w
	// How short may it be?
	sh := &window{}
	for _, f := range []float64{0.5, 0.25, 0.125} {
		s := g
		s.ForMS = int64(float64(g.ForMS) * f)
		k := try([]fault.Step{s}, runs)
		t := blameTest{What: describe([]fault.Step{s}), Runs: runs, Broken: k}
		sh.Tried = append(sh.Tried, t)
		b.Copies += runs
		fmt.Printf("blame of copy %d: shorter: %s\n", of.Copy, t)
	}
	b.Shorter = sh
	for _, t := range sh.Tried {
		if breaks(t.Broken) {
			sh.Found = true
		}
	}
	return b
}

// fisherGreater is the one-sided p-value of Fisher's exact test that a
// broke k of n against b of m by chance, when breaking is no likelier.
func fisherGreater(a, n, b, m int) float64 {
	total, broke := n+m, a+b
	lchoose := func(x, y int) float64 {
		if y < 0 || y > x {
			return math.Inf(-1)
		}
		l1, _ := math.Lgamma(float64(x + 1))
		l2, _ := math.Lgamma(float64(y + 1))
		l3, _ := math.Lgamma(float64(x - y + 1))
		return l1 - l2 - l3
	}
	den := lchoose(total, broke)
	p := 0.0
	for x := a; x <= n && x <= broke; x++ {
		p += math.Exp(lchoose(n, x) + lchoose(m, broke-x) - den)
	}
	return p
}

// spanOf finds the earliest and latest start among the tries that broke.
func spanOf(g fault.Step, tried []blameTest, breaks func(int) bool) (int64, int64, bool) {
	from, to, found := int64(math.MaxInt64), int64(-1), false
	for _, t := range tried {
		if !breaks(t.Broken) {
			continue
		}
		var ms float64
		if _, err := fmt.Sscanf(t.What[strings.Index(t.What, " at ")+4:], "%fs", &ms); err != nil {
			continue
		}
		v := int64(ms * 1000)
		found = true
		if v < from {
			from = v
		}
		if v > to {
			to = v
		}
	}
	return from, to, found
}

// ddmin is Zeller's delta debugging: a smallest subset of the steps (no
// step can be dropped) for which fails is still true.
func ddmin(steps []fault.Step, fails func([]fault.Step) bool) []fault.Step {
	n := 2
	for len(steps) >= 2 {
		chunks := split(steps, n)
		reduced := false
		for _, c := range chunks {
			if fails(c) {
				steps, n, reduced = c, 2, true
				break
			}
		}
		if !reduced && n > 2 {
			for i := range chunks {
				comp := complement(chunks, i)
				if fails(comp) {
					steps, n, reduced = comp, max(n-1, 2), true
					break
				}
			}
		}
		if !reduced {
			if n >= len(steps) {
				break
			}
			n = min(2*n, len(steps))
		}
	}
	return steps
}

func split(s []fault.Step, n int) [][]fault.Step {
	var out [][]fault.Step
	for i := 0; i < n; i++ {
		lo, hi := i*len(s)/n, (i+1)*len(s)/n
		if hi > lo {
			out = append(out, s[lo:hi])
		}
	}
	return out
}

func complement(chunks [][]fault.Step, skip int) []fault.Step {
	var out []fault.Step
	for i, c := range chunks {
		if i != skip {
			out = append(out, c...)
		}
	}
	return out
}

// scriptDuration is how long a copy with this script has to run: until the
// last fault has ended and the cluster had time to show the harm.
func scriptDuration(s []fault.Step, tail time.Duration) time.Duration {
	var end int64
	for _, x := range s {
		if e := x.AtMS + x.ForMS; e > end {
			end = e
		}
	}
	if len(s) == 0 {
		end = 30000 // a control runs as long as a short script
	}
	return time.Duration(end)*time.Millisecond + tail
}

var _ = cluster.All
