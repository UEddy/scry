// Package history records client operations with their start and end times,
// one JSON object per line, so a checker can judge them afterwards.
package history

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// Outcome of an operation as the client saw it.
const (
	OK      = "ok"      // the cluster confirmed it
	Fail    = "fail"    // the cluster refused it: it did not happen
	Unknown = "unknown" // no answer in time: it may or may not have happened
)

// Op is one client operation.
type Op struct {
	Process int    `json:"p"`
	Kind    string `json:"f"` // get, put, cas, add, read-set, lock, unlock
	Key     string `json:"k,omitempty"`
	Value   string `json:"v,omitempty"` // value written, or the new value of a cas
	Expect  string `json:"e,omitempty"` // the value a cas expects
	Read    string `json:"r,omitempty"` // value read
	Found   bool   `json:"found,omitempty"`
	Outcome string `json:"o"`
	Error   string `json:"err,omitempty"`
	Call    int64  `json:"call"` // nanoseconds since the history began
	Return  int64  `json:"ret"`
}

// Recorder appends operations to a file, safe for many goroutines.
type Recorder struct {
	mu    sync.Mutex
	w     *bufio.Writer
	f     *os.File
	start time.Time
}

// Create starts a new history file.
func Create(path string) (*Recorder, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &Recorder{w: bufio.NewWriter(f), f: f, start: time.Now()}, nil
}

// Now is the time since the history began, in nanoseconds.
func (r *Recorder) Now() int64 { return int64(time.Since(r.start)) }

// Add writes one finished operation.
func (r *Recorder) Add(op Op) {
	b, _ := json.Marshal(op)
	r.mu.Lock()
	r.w.Write(b)
	r.w.WriteByte('\n')
	r.mu.Unlock()
}

// Flush writes buffered operations to disk.
func (r *Recorder) Flush() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.w.Flush(); err != nil {
		return err
	}
	return r.f.Sync()
}

// Close flushes and closes the file.
func (r *Recorder) Close() error {
	if err := r.Flush(); err != nil {
		return err
	}
	return r.f.Close()
}

// Read loads a history.
func Read(rd io.Reader) ([]Op, error) {
	var ops []Op
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		if len(sc.Bytes()) == 0 {
			continue
		}
		var op Op
		if err := json.Unmarshal(sc.Bytes(), &op); err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}
	return ops, sc.Err()
}

// ReadFile loads a history from a file.
func ReadFile(path string) ([]Op, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Read(f)
}
