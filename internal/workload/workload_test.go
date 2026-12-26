package workload

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/nats-io/nats.go"

	"github.com/UEddy/scry/internal/history"
)

func TestOutcomeOfAWriteWithNoAnswerIsUnknown(t *testing.T) {
	if outcome(nil) != history.OK || outcome(errors.New("context deadline exceeded")) != history.Unknown {
		t.Fatal("outcome")
	}
}

// A write that never left the client did not happen; any other error may
// have come after the store took it.
func TestWriteOutcomeSetsApartWritesNeverSent(t *testing.T) {
	cases := map[string]string{
		"dial tcp 127.0.2.1:2391: connect: connection refused": history.Fail,
		"dial tcp 10.0.0.1:2391: connect: no route to host":    history.Fail,
		"context deadline exceeded":                            history.Unknown,
		"read tcp: connection reset by peer":                   history.Unknown,
		"EOF":                                                  history.Unknown,
	}
	for msg, want := range cases {
		if got := writeOutcome(errors.New(msg)); got != want {
			t.Errorf("%q: got %s, want %s", msg, got, want)
		}
	}
	if writeOutcome(nil) != history.OK {
		t.Error("nil error is not ok")
	}
}

func TestRotateStartsEachProcessOnAnotherMember(t *testing.T) {
	eps := []string{"a", "b", "c"}
	for p, want := range [][]string{{"a", "b", "c"}, {"b", "c", "a"}, {"c", "a", "b"}, {"a", "b", "c"}} {
		if got := rotate(eps, p); !reflect.DeepEqual(got, want) {
			t.Errorf("process %d: %v", p, got)
		}
	}
	if eps[0] != "a" {
		t.Error("rotate changed its input")
	}
}

func TestElementsSorted(t *testing.T) {
	if got := Elements("c,a,b"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatal(got)
	}
	if Elements("") != nil {
		t.Fatal("empty set")
	}
}

func TestWrongRevisionIsARefusalNotAFailure(t *testing.T) {
	yes := []error{
		errors.New("nats: wrong last sequence: 41"),
		nats.ErrKeyExists,
		fmt.Errorf("update: %w", nats.ErrKeyExists),
		&nats.APIError{ErrorCode: nats.JSErrCodeStreamWrongLastSequence, Description: "wrong last sequence"},
	}
	for _, e := range yes {
		if !isWrongRevision(e) {
			t.Errorf("%v: not a wrong revision", e)
		}
	}
	for _, e := range []error{errors.New("nats: timeout"), &nats.APIError{ErrorCode: 10077}} {
		if isWrongRevision(e) {
			t.Errorf("%v: a wrong revision", e)
		}
	}
}

// A secrets store answer that is not 2xx says nothing for certain: the
// store may have applied the write and then failed to answer (as the
// forwarding fault Scry found does), so it is unknown, not refused.
func TestBaoWriteOutcomes(t *testing.T) {
	if o, _ := baoWrite(baoAnswer{Status: 204}, nil); o != history.OK {
		t.Error("204")
	}
	if o, msg := baoWrite(baoAnswer{Status: 500, Errors: []string{"forward failed"}}, nil); o != history.Unknown || msg != "500 forward failed" {
		t.Error("500:", o, msg)
	}
	if o, _ := baoWrite(baoAnswer{}, errors.New("connect: connection refused")); o != history.Fail {
		t.Error("refused")
	}
}

func TestBaoVersionReadsValueAndVersion(t *testing.T) {
	a := baoAnswer{Status: 200, Body: map[string]interface{}{"data": map[string]interface{}{
		"data":     map[string]interface{}{"v": "p3-17"},
		"metadata": map[string]interface{}{"version": float64(9)},
	}}}
	v, ver, ok := baoVersion(a)
	if v != "p3-17" || ver != 9 || !ok {
		t.Fatal(v, ver, ok)
	}
	if _, _, ok := baoVersion(baoAnswer{Status: 404}); ok {
		t.Fatal("no data read as a value")
	}
}
