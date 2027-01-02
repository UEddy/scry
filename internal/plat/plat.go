// Package plat drives the VM platform through its command line, `plat`,
// with JSON output. Every call is one platform API operation.
package plat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// CLI is the command-line program; `plat` unless SCRY_PLAT says otherwise.
var CLI = func() string {
	if c := os.Getenv("SCRY_PLAT"); c != "" {
		return c
	}
	return "plat"
}()

// trace prints every call and its duration to stderr when SCRY_TRACE is set.
var trace = os.Getenv("SCRY_TRACE") != ""

var start = time.Now()

// Limit is the longest one call may take when its context sets no limit.
var Limit = 3 * time.Minute

// Run calls the command line and returns its standard output.
func Run(ctx context.Context, args ...string) ([]byte, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, Limit)
		defer cancel()
	}
	var out, errb bytes.Buffer
	cmd := exec.CommandContext(ctx, CLI, args...)
	cmd.Stdout, cmd.Stderr = &out, &errb
	t0 := time.Now()
	err := cmd.Run()
	if trace {
		fmt.Fprintf(os.Stderr, "[%8.3fs] %s %s (%dms)\n", t0.Sub(start).Seconds(), CLI, strings.Join(args, " "), time.Since(t0).Milliseconds())
	}
	if err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = strings.TrimSpace(out.String())
		}
		return out.Bytes(), fmt.Errorf("%s %s: %v: %s", CLI, strings.Join(args, " "), err, msg)
	}
	return out.Bytes(), nil
}

// JSON calls the command line with --json and decodes the answer into v.
func JSON(ctx context.Context, v any, args ...string) error {
	out, err := Run(ctx, append(args, "--json")...)
	if err != nil {
		return err
	}
	if v == nil {
		return nil
	}
	return json.Unmarshal(out, v)
}

type idOnly struct {
	ID string `json:"id"`
}

// Device is a machine's block or net.
type Device struct {
	Kind    string   `json:"kind"`
	Name    string   `json:"name"`
	Disk    string   `json:"disk,omitempty"`
	Address string   `json:"address,omitempty"`
	Network string   `json:"network,omitempty"`
	Names   []string `json:"names,omitempty"`
}

// Machine as the platform shows it.
type Machine struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phase string `json:"phase"`
	On    string `json:"on"`
	Shape struct {
		CPUs    int      `json:"cpus"`
		Memory  int64    `json:"memory"`
		Devices []Device `json:"devices"`
	} `json:"shape"`
}

// Address of the machine's net.
func (m Machine) Address(net string) string {
	for _, d := range m.Shape.Devices {
		if d.Kind == "net" && d.Name == net {
			return d.Address
		}
	}
	return ""
}

// Point as the platform shows it.
type Point struct {
	ID    string `json:"id"`
	Of    string `json:"of"`
	State string `json:"state"`
	Disks []struct {
		Name string `json:"name"`
		Disk string `json:"disk"`
	} `json:"disks"`
}

// Boot is the point's boot disk.
func (p Point) Boot() string {
	for _, d := range p.Disks {
		if d.Name == "boot" {
			return d.Disk
		}
	}
	return ""
}

// NetworkCreate makes a network and returns its id.
func NetworkCreate(ctx context.Context, name string) (string, error) {
	var r idOnly
	err := JSON(ctx, &r, "network", "create", "--name", name)
	return r.ID, err
}

// DiskFromImage makes a disk from an OCI image and waits until it is ready.
func DiskFromImage(ctx context.Context, image, name string) (string, error) {
	var r idOnly
	if err := JSON(ctx, &r, "disk", "from-image", image, "--name", name); err != nil {
		return "", err
	}
	_, err := Run(ctx, "disk", "wait", r.ID)
	return r.ID, err
}

// DiskCopy copies a disk and waits until the copy is ready.
func DiskCopy(ctx context.Context, disk, name string) (string, error) {
	var r idOnly
	if err := JSON(ctx, &r, "disk", "copy", disk, "--name", name); err != nil {
		return "", err
	}
	_, err := Run(ctx, "disk", "wait", r.ID)
	return r.ID, err
}

// Spec says how to make a machine.
type Spec struct {
	Name    string
	Disk    string
	Point   string // carry on from this point
	CPUs    int
	Memory  string // such as 512M
	Most    string // memory it may grow to
	Network string
	Address string
	KnownAs []string
	Args    []string
	On      string // the worker it goes on; the platform picks when empty
}

// MachineCreate makes a machine and waits until it runs.
func MachineCreate(ctx context.Context, s Spec) (Machine, error) {
	args := []string{"machine", "create", s.Disk, "--name", s.Name, "--wait"}
	if s.Point != "" {
		args = append(args, "--point", s.Point)
	} else {
		if s.CPUs > 0 {
			args = append(args, "--cpus", fmt.Sprint(s.CPUs))
		}
		if s.Memory != "" {
			args = append(args, "--memory", s.Memory)
		}
		if s.Most != "" {
			args = append(args, "--most-memory", s.Most)
		}
	}
	if s.On != "" {
		args = append(args, "--on", s.On)
	}
	net := "eth0=" + s.Network
	if s.Address != "" {
		net += ":" + s.Address
	}
	args = append(args, "--net", net)
	for _, name := range s.KnownAs {
		args = append(args, "--known-as", "eth0="+name)
	}
	var m Machine
	if len(s.Args) > 0 {
		// JSON flag must come before the command's own arguments.
		out, err := Run(ctx, append(append(args, "--json", "--"), s.Args...)...)
		if err != nil {
			m.ID = madeAnyway(err)
			return m, err
		}
		return m, json.Unmarshal(out, &m)
	}
	err := JSON(ctx, &m, args...)
	if err != nil {
		m.ID = madeAnyway(err)
	}
	return m, err
}

var creating = regexp.MustCompile(`Creating machine (mch_[0-9a-f]+)`)

// madeAnyway finds the machine a failed create made before it failed, as
// when it was made but never came to run: it is there, stopped, and has to
// be removed like any other.
func madeAnyway(err error) string {
	if m := creating.FindStringSubmatch(err.Error()); m != nil {
		return m[1]
	}
	return ""
}

// Get returns a machine.
func Get(ctx context.Context, id string) (Machine, error) {
	var m Machine
	err := JSON(ctx, &m, "machine", "get", id)
	return m, err
}

// Do runs a machine verb that takes --wait, such as pause, resume,
// hibernate or wake, and returns how long it took.
func Do(ctx context.Context, verb, id string, extra ...string) (time.Duration, error) {
	start := time.Now()
	_, err := Run(ctx, append([]string{"machine", verb, id, "--wait"}, extra...)...)
	return time.Since(start), err
}

// Capture takes a point of a machine and waits until it is ready.
func Capture(ctx context.Context, id, name string) (Point, error) {
	p, err := CaptureStart(ctx, id, name)
	if err != nil {
		return p, err
	}
	return PointWait(ctx, p.ID)
}

// CaptureStart takes a point of a machine without waiting for it to be ready.
func CaptureStart(ctx context.Context, id, name string) (Point, error) {
	var p Point
	err := JSON(ctx, &p, "machine", "capture", id, "--name", name)
	return p, err
}

// PointWait waits until a point is ready and returns it.
func PointWait(ctx context.Context, id string) (Point, error) {
	p := Point{ID: id}
	if _, err := Run(ctx, "point", "wait", p.ID); err != nil {
		return p, err
	}
	err := JSON(ctx, &p, "point", "get", p.ID)
	return p, err
}

// WriteFile writes a file inside a machine.
func WriteFile(ctx context.Context, id, path, local string, mode string) error {
	args := []string{"machine", "fs", "write", id, path, "--input", local}
	if mode != "" {
		args = append(args, "--mode", mode)
	}
	_, err := Run(ctx, args...)
	return err
}

// ReadFile reads a file from inside a machine.
func ReadFile(ctx context.Context, id, path string) ([]byte, error) {
	return Run(ctx, "machine", "fs", "read", id, path)
}

// Exec runs a command inside a machine and returns its output.
func Exec(ctx context.Context, id string, cmd ...string) ([]byte, error) {
	return Run(ctx, append([]string{"machine", "exec", id, "--"}, cmd...)...)
}

// ExecStream runs a command inside a machine and streams its standard output
// as it comes, instead of buffering until the command exits. The caller reads
// the returned reader and calls stop() to end the command and free it; reading
// returns io.EOF once stopped or when the command ends. It is how Scry watches
// a relay's resume-count over one long-lived call instead of spawning a fresh
// `machine exec` for every poll.
func ExecStream(ctx context.Context, id string, cmd ...string) (io.ReadCloser, func(), error) {
	args := append([]string{"machine", "exec", id, "--"}, cmd...)
	c := exec.CommandContext(ctx, CLI, args...)
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	c.Stderr = nil
	if err := c.Start(); err != nil {
		return nil, nil, err
	}
	var once sync.Once
	stop := func() {
		once.Do(func() {
			if c.Process != nil {
				c.Process.Kill()
			}
			out.Close()
			c.Wait()
		})
	}
	return out, stop, nil
}

// Workers lists the names of the cluster's workers, in name order.
func Workers(ctx context.Context) ([]string, error) {
	out, err := Run(ctx, "node", "list", "--json")
	if err != nil {
		return nil, err
	}
	var r struct {
		Members []struct {
			Kind string `json:"kind"`
			Name string `json:"name"`
		} `json:"members"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, err
	}
	var names []string
	for _, m := range r.Members {
		if m.Kind == "worker" && m.Name != "" {
			names = append(names, m.Name)
		}
	}
	sort.Strings(names)
	return names, nil
}

// Move moves a running machine to another worker and waits until it runs
// there. The platform calls a move off when the machine cannot be held still
// briefly enough; that is tried once more.
func Move(ctx context.Context, id, to string) (time.Duration, error) {
	start := time.Now()
	args := []string{"machine", "move", id, "--wait"}
	if to != "" {
		args = append(args, "--to", to)
	}
	_, err := Run(ctx, args...)
	if err != nil && ctx.Err() == nil {
		_, err = Run(ctx, args...)
	}
	return time.Since(start), err
}
