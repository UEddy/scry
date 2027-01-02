package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// runVerify calls verifyReport on a published report and captures its output.
func runVerify(t *testing.T, path string) (bool, string) {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	ok, _, err := verifyReport(path)
	w.Close()
	os.Stdout = old
	if err != nil {
		t.Fatalf("verify %s: %v", path, err)
	}
	out, _ := io.ReadAll(r)
	return ok, string(out)
}

// Runs from before the byte-for-byte moment check recorded no connection
// counts. Verify must say so, not print MISMATCH, and not fail (nor pass) that
// check.
func TestVerifyPredatingRunNotRecorded(t *testing.T) {
	for _, name := range []string{"030-first-full-run", "031-thirty-two-copies"} {
		ok, out := runVerify(t, "../../results/"+name+"/report.json")
		if !ok {
			t.Errorf("%s: a run predating the moment check should not fail verify\n%s", name, out)
		}
		if !strings.Contains(out, "not recorded in this run") {
			t.Errorf("%s: want 'not recorded in this run', got:\n%s", name, out)
		}
		if strings.Contains(out, "MISMATCH") {
			t.Errorf("%s: a predating run should print no MISMATCH, got:\n%s", name, out)
		}
	}
}

// The early-release control lets traffic go before the copies are consistent,
// so its data at the moment does not agree. Verify must fail it.
func TestVerifyEarlyReleaseControlFails(t *testing.T) {
	ok, out := runVerify(t, "../../results/073-early-release-control/report.json")
	if ok {
		t.Errorf("073-early-release-control should fail verify, it released early\n%s", out)
	}
	if !strings.Contains(out, "copies did not agree") {
		t.Errorf("want the same-data mismatch, got:\n%s", out)
	}
}

// captureCmd runs verifyCmd and returns its error and printed output.
func captureCmd(t *testing.T, args ...string) (error, string) {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := verifyCmd(args)
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return err, string(out)
}

// A run predating the moment check must not end with "every report checked
// out"; it says instead that there was no moment to check.
func TestVerifySummaryPredatingRun(t *testing.T) {
	err, out := captureCmd(t, "../../results/030-first-full-run/report.json")
	if err != nil {
		t.Fatalf("predating run should not error: %v", err)
	}
	if strings.Contains(out, "every report checked out") {
		t.Errorf("predating run should not end with 'every report checked out':\n%s", out)
	}
	if !strings.Contains(out, "no moment was recorded to check") {
		t.Errorf("want the 'no moment was recorded to check' summary, got:\n%s", out)
	}
}

// A clean checked run ends with "every report checked out".
func TestVerifySummaryCheckedRun(t *testing.T) {
	err, out := captureCmd(t, "../../results/115-0.1.25/report.json")
	if err != nil {
		t.Fatalf("clean run should not error: %v", err)
	}
	if !strings.Contains(out, "every report checked out") {
		t.Errorf("clean run should end with 'every report checked out', got:\n%s", out)
	}
}

// A clean checked run re-derives without any mismatch.
func TestVerifyCheckedRunPasses(t *testing.T) {
	for _, name := range []string{"073-checked-cut-3", "115-0.1.25", "116-etcd-3.4.3"} {
		ok, out := runVerify(t, "../../results/"+name+"/report.json")
		if !ok {
			t.Errorf("%s: a clean checked run should pass verify\n%s", name, out)
		}
		if strings.Contains(out, "MISMATCH") {
			t.Errorf("%s: clean run should print no MISMATCH, got:\n%s", name, out)
		}
	}
}
