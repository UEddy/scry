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
	// Confirm is the smallest set found, on fresh copies. When they did not
	// say it breaks, the set is kept as Unconfirmed and Guilty stays empty.
	Confirm     *blameTest   `json:"confirm,omitempty"`
	Unconfirmed []fault.Step `json:"unconfirmed,omitempty"`
	// AllBreak: all the copy's faults together break it clearly more
	// often than no fault, whether or not a smaller set was found.
	AllBreak bool       `json:"all_break,omitempty"`
	Why      *whyResult `json:"why,omitempty"`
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
		if to, ok := strings.CutPrefix(x.Kind, fault.HoldPrefix); ok {
			p = append(p, fmt.Sprintf("hold back %s to %s at %.1fs for %.1fs", x.Member, to, float64(x.AtMS)/1000, float64(x.ForMS)/1000))
			continue
		}
		if x.Kind == fault.Cut {
			p = append(p, fmt.Sprintf("cut %s at %.1fs", x.Member, float64(x.AtMS)/1000))
			continue
		}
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
func blame(of copyRun, runs int, try func(script []fault.Step, runs int) (int, int)) blameResult {
	b := blameResult{Of: of.Copy, Faults: fault.Steps(of.Events, of.Plan.For)}
	// Copies of one point drift apart, and some break with no fault at
	// all. So a set of faults counts as breaking it only when it breaks
	// clearly more copies than no fault does (Fisher's exact test, one
	// sided), with the no-fault rate taken from twice the copies.
	base, baseN := try(nil, 2*runs)
	control := blameTest{What: "no fault", Runs: baseN, Broken: base}
	b.Tests = append(b.Tests, control)
	b.Copies += 2 * runs
	b.Control = &control
	fmt.Printf("blame of copy %d: %s\n", of.Copy, control)
	breaksOf := func(k, n int) bool { return k > 0 && fisherGreater(k, n, base, baseN) < 0.1 }
	run := func(s []fault.Step, what string) blameTest {
		k, n := try(s, runs)
		b.Copies += runs
		return blameTest{What: what, Runs: n, Broken: k}
	}
	// Each set tried gets runs copies, and up to twice as many again while
	// its count is neither clearly above nor clearly at the no-fault rate.
	// It counts as breaking at p < 0.05.
	test := func(s []fault.Step, what string) bool {
		t := run(s, what)
		for i := 0; i < 2; i++ {
			if p := fisherGreater(t.Broken, t.Runs, base, baseN); t.Broken > 0 && p >= 0.02 && p <= 0.5 {
				more := run(s, what)
				t.Runs += more.Runs
				t.Broken += more.Broken
			}
		}
		b.Tests = append(b.Tests, t)
		fmt.Printf("blame of copy %d: %s\n", of.Copy, t)
		return t.Broken > 0 && fisherGreater(t.Broken, t.Runs, base, baseN) < 0.05
	}
	if !test(b.Faults, "all its faults: "+describe(b.Faults)) {
		return b
	}
	b.AllBreak = true
	found := ddmin(b.Faults, func(s []fault.Step) bool { return test(s, describe(s)) })
	// With many sets tried, one can break by chance. So the set found is
	// tried once more on fresh copies, twice as many, and named only if
	// they alone say so. On a made-up copy this keeps a set without the
	// cause from being named (blame_sim_test.go).
	c := run(found, "fresh copies: "+describe(found))
	c2 := run(found, "fresh copies: "+describe(found))
	c.Runs += c2.Runs
	c.Broken += c2.Broken
	b.Confirm = &c
	fmt.Printf("blame of copy %d: %s\n", of.Copy, c)
	if !(c.Broken > 0 && fisherGreater(c.Broken, c.Runs, base, baseN) < 0.05) {
		b.Unconfirmed = found
		fmt.Printf("blame of copy %d: %s did not hold up on fresh copies\n", of.Copy, describe(found))
		return b
	}
	b.Guilty = found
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
		t := run([]fault.Step{s}, describe([]fault.Step{s}))
		b.Members = append(b.Members, t)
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
		t := run([]fault.Step{s}, describe([]fault.Step{s}))
		w.Tried = append(w.Tried, t)
		fmt.Printf("blame of copy %d: moved: %s\n", of.Copy, t)
	}
	w.Tried = append(w.Tried, blameTest{What: describe([]fault.Step{g}), Runs: runs, Broken: runs})
	sort.Slice(w.Tried, func(i, j int) bool { return w.Tried[i].What < w.Tried[j].What })
	w.From, w.To, w.Found = spanOf(g, w.Tried, breaksOf)
	b.Window = w
	// How short may it be? (A cut has no length.)
	sh := &window{}
	for _, f := range []float64{0.5, 0.25, 0.125} {
		if g.Kind == fault.Cut {
			break
		}
		s := g
		s.ForMS = int64(float64(g.ForMS) * f)
		t := run([]fault.Step{s}, describe([]fault.Step{s}))
		sh.Tried = append(sh.Tried, t)
		fmt.Printf("blame of copy %d: shorter: %s\n", of.Copy, t)
	}
	b.Shorter = sh
	for _, t := range sh.Tried {
		if breaksOf(t.Broken, t.Runs) {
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
func spanOf(g fault.Step, tried []blameTest, breaks func(k, n int) bool) (int64, int64, bool) {
	from, to, found := int64(math.MaxInt64), int64(-1), false
	for _, t := range tried {
		if !breaks(t.Broken, t.Runs) {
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

// whyResult says which messages a failure takes: the guilty faults are done
// again many times, each time with what one machine sends to one other held
// back around the moment of the fault (and then let go, so nothing is lost),
// and the links whose holding makes the failure clearly rarer or commoner
// are named. Between members each link is tried whole, then for each
// channel apart: the stores' own traffic, and client requests and answers.
type whyResult struct {
	Guilty []fault.Step `json:"guilty"`
	Base   blameTest    `json:"base"`   // the guilty faults, nothing held back
	Window int64        `json:"window"` // ms held back before and after the fault's start
	Links  []whyLink    `json:"links"`
	Takes  []string     `json:"takes"` // links without which it breaks clearly less often, again on a second look
	Copies int          `json:"copies"`
	// TooRare: the faults alone broke it in under a quarter of the copies,
	// and no link was tried.
	TooRare bool `json:"too_rare,omitempty"`
}

type whyLink struct {
	From    string    `json:"from"`
	To      string    `json:"to"`
	Channel string    `json:"channel,omitempty"`
	Test    blameTest `json:"test"`
	Less    bool      `json:"less"` // held back, it breaks clearly less often
	More    bool      `json:"more"` // held back, it breaks clearly more often
	// With many links tried, one can look decisive by chance. So a link
	// that looks so is tried again on fresh copies, beside the faults alone
	// again, and named only if the fresh copies alone say so (p below 0.05
	// shared among every link tried again). On a made-up system where no
	// link matters this names a link about 1 time in 100 (why_sim_test.go).
	Again     *blameTest `json:"again,omitempty"`
	BaseAgain *blameTest `json:"base_again,omitempty"`
	Holds     bool       `json:"holds"`
}

func (w whyLink) name() string {
	n := w.From + " to " + w.To
	if w.Channel != "" {
		n += " (" + map[string]string{"peer": "their own traffic", "client": "client traffic"}[w.Channel] + ")"
	}
	return n
}

func bar(k, n int) string {
	if n == 0 {
		return strings.Repeat(".", 20)
	}
	f := (k*20 + n/2) / n
	return strings.Repeat("#", f) + strings.Repeat(".", 20-f)
}

func why(of int, guilty []fault.Step, runs int, around time.Duration, channels bool, try func(script []fault.Step, runs int) (int, int)) *whyResult {
	if len(guilty) == 0 {
		return nil
	}
	w := &whyResult{Guilty: guilty, Window: around.Milliseconds()}
	bk, bn := try(guilty, runs)
	w.Copies += runs
	w.Base = blameTest{What: "nothing held back: " + describe(guilty), Runs: bn, Broken: bk}
	fmt.Printf("why of copy %d: %s %s\n", of, bar(bk, bn), w.Base)
	// A link can only show itself by making the failure rarer, so a failure
	// that is rare to begin with needs more copies a link: at 3 of 24 even
	// a link without which it never breaks could not be told from chance
	// with 24 copies. So take as many copies a link as a perfect link would
	// need to show (up to four times as many), or, if even that is too
	// few, say so and spend no more.
	if m := copiesToShow(bk, bn, runs); m == 0 {
		w.TooRare = true
		fmt.Printf("why of copy %d: the faults alone broke it in %d of %d, too rarely for holding back a link to show anything\n", of, bk, bn)
		return w
	} else if m > runs {
		fmt.Printf("why of copy %d: the faults alone broke it in %d of %d, so %d copies a link instead of %d\n", of, bk, bn, m, runs)
		runs = m
	}
	machines := []string{"c", "n1", "n2", "n3"}
	for _, from := range machines {
		for _, to := range machines {
			if from == to || !near(guilty, from, to) {
				continue
			}
			chans := []string{""}
			if channels && from != "c" && to != "c" {
				chans = []string{"", "peer", "client"}
			}
			for _, ch := range chans {
				kind := fault.HoldPrefix + to
				if ch != "" {
					kind += "/" + ch
				}
				script := withHolds(guilty, kind, from, around)
				k, n := try(script, runs)
				w.Copies += runs
				l := whyLink{From: from, To: to, Channel: ch}
				l.Test = blameTest{What: "held back: " + l.name(), Runs: n, Broken: k}
				l.Less = fisherGreater(bk, bn, k, n) < 0.1
				l.More = fisherGreater(k, n, bk, bn) < 0.1
				mark := ""
				switch {
				case l.Less:
					mark = "   <- without it, less often? a second look follows"
				case l.More:
					mark = "   <- held back, more often"
				}
				w.Links = append(w.Links, l)
				fmt.Printf("why of copy %d: %s %s%s\n", of, bar(k, n), l.Test, mark)
			}
		}
	}
	// The second look, for each link that looked decisive: the faults alone
	// once more on fresh copies (shared by every link looked at again), and
	// each such link on twice as many fresh copies again.
	var bk2, bn2 int
	looked := false
	flagged := 0
	for _, l := range w.Links {
		if l.Less {
			flagged++
		}
	}
	for i := range w.Links {
		l := &w.Links[i]
		if !l.Less {
			continue
		}
		if !looked {
			bk2, bn2 = try(guilty, 2*runs)
			w.Copies += 2 * runs
			looked = true
			fmt.Printf("why of copy %d: second look: %s again, nothing held back\n", of, bar(bk2, bn2)+" "+blameTest{What: "faults alone", Runs: bn2, Broken: bk2}.String())
		}
		kind := fault.HoldPrefix + l.To
		if l.Channel != "" {
			kind += "/" + l.Channel
		}
		script := withHolds(guilty, kind, l.From, around)
		k2, n2 := try(script, 2*runs)
		w.Copies += 2 * runs
		l.BaseAgain = &blameTest{What: "again, nothing held back", Runs: bn2, Broken: bk2}
		l.Again = &blameTest{What: "again, held back: " + l.name(), Runs: n2, Broken: k2}
		// Decided on the fresh copies alone, with 5% shared among every
		// link looked at again: the first pass picked these links because
		// they looked decisive, so its counts would argue for them twice.
		l.Holds = fisherGreater(bk2, bn2, k2, n2) < 0.05/float64(flagged)
		verdict := "did not hold up"
		if l.Holds {
			verdict = "held up"
			w.Takes = append(w.Takes, l.name())
		}
		fmt.Printf("why of copy %d: second look: %s %s; %s\n", of, bar(k2, n2), l.Again, verdict)
	}
	if len(w.Takes) > 0 {
		fmt.Printf("why of copy %d: it takes what went from %s, within %v of the fault\n", of, strings.Join(w.Takes, "; "), around)
	} else {
		fmt.Printf("why of copy %d: holding back no one link made it clearly rarer\n", of)
	}
	return w
}

// withHolds adds to the guilty faults one hold of a link around each of
// them: what from sends as kind says is held back from around before the
// fault's start to around after it, then let go. Holds that would overlap
// are joined.
func withHolds(guilty []fault.Step, kind, from string, around time.Duration) []fault.Step {
	starts := make([]int64, 0, len(guilty))
	for _, g := range guilty {
		starts = append(starts, g.AtMS)
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i] < starts[j] })
	script := append([]fault.Step(nil), guilty...)
	a := around.Milliseconds()
	var last *fault.Step
	var holds []fault.Step
	for _, at := range starts {
		from0, to0 := max(0, at-a), at+a
		if last != nil && from0 <= last.AtMS+last.ForMS {
			last.ForMS = to0 - last.AtMS
			continue
		}
		holds = append(holds, fault.Step{Kind: kind, Member: from, AtMS: from0, ForMS: to0 - from0})
		last = &holds[len(holds)-1]
	}
	script = append(script, holds...)
	sort.Slice(script, func(i, j int) bool { return script[i].AtMS < script[j].AtMS })
	return script
}

// whyNear: try only the links that touch a member the guilty faults land
// on. A fault on n1 can only take what goes to or from n1, so the other
// links would spend copies and add chances of naming one by luck.
var whyNear = true

func near(guilty []fault.Step, from, to string) bool {
	if !whyNear {
		return true
	}
	for _, g := range guilty {
		if g.Member == from || g.Member == to {
			return true
		}
	}
	return false
}

// copiesToShow is how many copies a link needs, at least runs and at most
// four times that, for a link without which the failure never happens to
// stand out from a failure that happens bk times in bn; 0 if no number up
// to four times runs is enough.
func copiesToShow(bk, bn, runs int) int {
	if bn == 0 || bk == 0 {
		return 0
	}
	rate := float64(bk) / float64(bn)
	for m := 1; m <= 4; m++ {
		n := m * runs
		k := int(math.Round(rate * float64(n)))
		if k > 0 && fisherGreater(k, n, 0, n) < 0.05 {
			return n
		}
	}
	return 0
}
