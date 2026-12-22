package main

import "testing"

func TestFit(t *testing.T) {
	for _, c := range []struct{ cpus, settle, par, sweep int }{
		{2, 10, 2, 4},
		{4, 20, 4, 8},
		{8, 20, 4, 8},
	} {
		o := &options{Settle: -1, SettleParallel: -1, Sweep: -1, SweepParallel: -1}
		fit(o, c.cpus)
		if o.Settle != c.settle || o.SettleParallel != c.par || o.Sweep != c.sweep || o.SweepParallel != c.sweep {
			t.Errorf("%d CPUs: got settle %d/%d sweep %d/%d", c.cpus, o.Settle, o.SettleParallel, o.Sweep, o.SweepParallel)
		}
	}
	o := &options{Settle: 0, SettleParallel: -1, Sweep: 0, SweepParallel: -1}
	fit(o, 4)
	if o.Settle != 0 || o.Sweep != 0 {
		t.Errorf("0 should skip, got settle %d sweep %d", o.Settle, o.Sweep)
	}
}
