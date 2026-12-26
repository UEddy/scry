package fault

import (
	"testing"
	"time"
)

func TestKnownKinds(t *testing.T) {
	for _, k := range []string{"none", "pause", "cut", "clock+deafen", "pause+crash"} {
		if !Known(k) {
			t.Errorf("%s not known", k)
		}
	}
	for _, k := range []string{"", "nap", "pause+", "+pause", "pause+nap", "none+pause"} {
		if Known(k) {
			t.Errorf("%q known", k)
		}
	}
}

func TestStepsLeaveOutFaultsThatFailed(t *testing.T) {
	ev := []Event{
		{Kind: Pause, Member: "n1", AtMS: 1000},
		{Kind: Crash, Member: "n2", AtMS: 9000, Error: "machine busy"},
		{Kind: Cut, Member: "n3", AtMS: 17000},
	}
	s := Steps(ev, 8*time.Second)
	if len(s) != 2 || s[0].Member != "n1" || s[1].Kind != Cut || s[0].ForMS != 8000 {
		t.Fatalf("%+v", s)
	}
}
