package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

// verify re-derives a run's headline numbers from its report.json and checks
// the claims that one run stands behind: the moment held no machine, every
// checked moment was consistent, no byte arrived before its sender sent it,
// and every copy agreed on the data at the moment. It reads the report Scry
// already writes; it runs nothing and needs no cluster. One command, so a
// reader can confirm the numbers in the README against the raw report.

type vReport struct {
	Started string `json:"started"`
	Cut     *struct {
		PauseMS   int64 `json:"PauseMS"`
		CaptureMS int64 `json:"CaptureMS"`
		HeldMS    int64 `json:"HeldMS"`
		StillMS   int64 `json:"StillMS"`
		ReadyMS   int64 `json:"ReadyMS"`
		Signal    bool  `json:"Signal"`
		Origin    struct {
			Machines int   `json:"machines"`
			Held     int   `json:"held"`
			Pairs    int   `json:"pairs"`
			InFlight int64 `json:"in_flight"`
			Bytes    int64 `json:"bytes"`
			OK       bool  `json:"ok"`
		} `json:"Origin"`
	} `json:"cut"`
	Settle *struct {
		Copies     int   `json:"copies"`
		CutChecked int   `json:"cut_checked"`
		CutOK      int   `json:"cut_ok"`
		CutPairs   int   `json:"cut_pairs"`
		CutBytes   int64 `json:"cut_bytes"`
		CutLost    int64 `json:"cut_in_flight_bytes"`
		CarryAtCut int   `json:"carry_at_cut"`
		CarryKept  int   `json:"carry_kept"`
		CarryEnded int   `json:"carry_ended"`
		Identical  *struct {
			Revision int64  `json:"revision"`
			Hash     uint32 `json:"hash"`
			Members  int    `json:"members_checked"`
			Agree    bool   `json:"agree"`
			Differ   int    `json:"differ"`
			Silent   int    `json:"silent"`
		} `json:"identical,omitempty"`
	} `json:"settle,omitempty"`
	Sweep []struct {
		Copy   int  `json:"copy"`
		Broken bool `json:"broken"`
	} `json:"sweep,omitempty"`
}

// bytesStr gives the exact byte count with a decimal MB/GB approximation, the
// same units the README uses, so the two can be compared digit for digit.
func bytesStr(b int64) string {
	switch {
	case b >= 1e9:
		return fmt.Sprintf("%d bytes (%.2f GB)", b, float64(b)/1e9)
	case b >= 1e6:
		return fmt.Sprintf("%d bytes (%.1f MB)", b, float64(b)/1e6)
	default:
		return fmt.Sprintf("%d bytes", b)
	}
}

// verifyReport prints the re-derived numbers for one report. ok is false if any
// invariant the report must satisfy does not hold; momentChecked is false when
// the run predates the byte-for-byte moment check and so recorded nothing to
// re-derive for the moment.
func verifyReport(path string) (ok, momentChecked bool, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, false, err
	}
	var r vReport
	if err := json.Unmarshal(b, &r); err != nil {
		return false, false, fmt.Errorf("%s: %w", path, err)
	}
	ok = true
	fail := func(cond bool, msg string) string {
		if cond {
			return "ok"
		}
		ok = false
		return "MISMATCH: " + msg
	}
	fmt.Printf("%s  (run started %s)\n", path, r.Started)

	if r.Cut != nil {
		c := r.Cut
		paused := "no machine was paused"
		if c.HeldMS > 0 {
			paused = fmt.Sprintf("machines paused %d ms (pause-cut path)", c.HeldMS)
		}
		fmt.Printf("  moment: %s; traffic between machines held %d ms; virtax captured in %d ms; points ready after %d ms\n",
			paused, c.StillMS, c.CaptureMS, c.ReadyMS)
		if c.Signal {
			fmt.Printf("          traffic let go on the guest resume-count, before the points were stored\n")
		}
		o := c.Origin
		if o.Machines == 0 {
			// An early run from before the byte-for-byte moment check: it
			// recorded no connection counts, so there is nothing to re-derive.
			fmt.Printf("  origin moment: not recorded in this run (predates the byte-for-byte moment check)\n")
		} else {
			momentChecked = true
			fmt.Printf("  origin moment: %d connections over %d machines, %s compared, %d bytes in flight, check %s\n",
				o.Pairs, o.Machines, bytesStr(o.Bytes), o.InFlight,
				fail(o.OK, "the origin's own moment did not check out"))
		}
	}

	if s := r.Settle; s != nil {
		if s.CutChecked == 0 {
			// Predates the byte-for-byte moment check: no connection counts
			// recorded, so this is neither a pass nor a failure.
			fmt.Printf("  checked moments: not recorded in this run (predates the byte-for-byte moment check)\n")
		} else {
			momentChecked = true
			fmt.Printf("  checked moments: %d of %d copies consistent, %d connections, %s compared, %d bytes in flight  [%s]\n",
				s.CutOK, s.CutChecked, s.CutPairs, bytesStr(s.CutBytes), s.CutLost,
				fail(s.CutOK == s.CutChecked, "a copy's moment was inconsistent"))
		}
		if s.CarryAtCut > 0 {
			fmt.Printf("  carried on: %d of %d connections open at the moment kept their stream through the fork\n",
				s.CarryKept, s.CarryAtCut)
		}
		if id := s.Identical; id != nil {
			detail := fmt.Sprintf("%d differ", id.Differ)
			if id.Silent > 0 {
				detail += fmt.Sprintf(", %d could not be read", id.Silent)
			}
			if !id.Agree && id.Differ == 0 && id.Silent == 0 {
				// agree is false for another reason the report records (e.g. a
				// member could not be probed): don't let "0 differ" read as a pass.
				detail += ", agreement could not be confirmed"
			}
			fmt.Printf("  same data: %d members checked at revision %d, %s  [%s]\n",
				id.Members, id.Revision, detail,
				fail(id.Agree, "copies did not agree on the data at the moment"))
		}
	}

	if len(r.Sweep) > 0 {
		broke := 0
		for _, c := range r.Sweep {
			if c.Broken {
				broke++
			}
		}
		fmt.Printf("  sweep: %d copies, %d broke, %d kept every confirmed write\n", len(r.Sweep), broke, len(r.Sweep)-broke)
	}
	return ok, momentChecked, nil
}

func verifyCmd(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: scry verify [report.json ...]")
		fmt.Fprintln(os.Stderr, "re-derive a run's headline numbers from its report and check its invariants")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	paths := fs.Args()
	if len(paths) == 0 {
		paths = []string{"scry-out/report.json"}
	}
	allOK, anyChecked := true, false
	for _, p := range paths {
		ok, checked, err := verifyReport(p)
		if err != nil {
			return err
		}
		if !ok {
			allOK = false
		}
		if checked {
			anyChecked = true
		}
		fmt.Println()
	}
	if !allOK {
		return fmt.Errorf("a report did not check out")
	}
	if !anyChecked {
		// Nothing failed, but no run recorded a moment to re-derive.
		if len(paths) == 1 {
			fmt.Println("no moment was recorded to check in this run")
		} else {
			fmt.Println("no moment was recorded to check in these runs")
		}
		return nil
	}
	fmt.Println("every report checked out")
	return nil
}
