// Package workload drives a key-value cluster with client operations and records
// each one in a history.
package workload

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/history"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
	"go.uber.org/zap"
)

// Config says what a workload does.
type Config struct {
	Endpoints []string      // one client process per endpoint, round robin
	Processes int           // how many concurrent client processes
	Keys      int           // register workload: how many keys
	Duration  time.Duration // how long to run
	Timeout   time.Duration // per operation
	TTL       int           // lock workload: lease TTL in seconds
	Hold      time.Duration // lock workload: work done while holding the lock, between read and write
	Think     time.Duration // pause between one process's operations
	Seed      int64
}

func client(endpoint string, timeout time.Duration) (*clientv3.Client, error) {
	return clientv3.New(clientv3.Config{
		Endpoints:            []string{endpoint},
		DialTimeout:          timeout,
		DialKeepAliveTime:    time.Second,
		DialKeepAliveTimeout: timeout,
		Logger:               zap.NewNop(),
	})
}

// outcome turns a client error into what we know about the operation.
func outcome(err error) string {
	if err == nil {
		return history.OK
	}
	return history.Unknown
}

// Register runs gets, puts and compare-and-sets on a few keys.
func Register(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	var wg sync.WaitGroup
	errs := make(chan error, cfg.Processes)
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			cli, err := client(cfg.Endpoints[p%len(cfg.Endpoints)], cfg.Timeout)
			if err != nil {
				errs <- err
				return
			}
			defer cli.Close()
			rng := rand.New(rand.NewSource(cfg.Seed + int64(p)))
			last := map[string]string{}
			for seq := 0; ctx.Err() == nil; seq++ {
				key := "r" + strconv.Itoa(rng.Intn(cfg.Keys))
				value := fmt.Sprintf("%d.%d", p, seq)
				op := history.Op{Process: p, Key: key}
				octx, ocancel := context.WithTimeout(context.Background(), cfg.Timeout)
				op.Call = rec.Now()
				switch r := rng.Intn(10); {
				case r < 4:
					op.Kind = "get"
					resp, err := cli.Get(octx, key)
					if err != nil {
						op.Outcome, op.Error = history.Fail, err.Error() // a failed read changed nothing
					} else {
						op.Outcome = history.OK
						if len(resp.Kvs) > 0 {
							op.Found, op.Read = true, string(resp.Kvs[0].Value)
							last[key] = op.Read
						}
					}
				case r < 7:
					op.Kind, op.Value = "put", value
					_, err := cli.Put(octx, key, value)
					op.Outcome = outcome(err)
					if err != nil {
						op.Error = err.Error()
					}
				default:
					op.Kind, op.Value, op.Expect = "cas", value, last[key]
					resp, err := cli.Txn(octx).
						If(clientv3.Compare(clientv3.Value(key), "=", op.Expect)).
						Then(clientv3.OpPut(key, value)).Commit()
					switch {
					case err != nil:
						op.Outcome, op.Error = history.Unknown, err.Error()
					case resp.Succeeded:
						op.Outcome = history.OK
					default:
						op.Outcome = history.Fail
					}
				}
				op.Return = rec.Now()
				ocancel()
				rec.Add(op)
				if cfg.Think > 0 {
					time.Sleep(cfg.Think)
				}
			}
		}(p)
	}
	wg.Wait()
	close(errs)
	return errors.Join(drain(errs)...)
}

const setKey = "/scry/set"

// LockSet: each process takes a lock, reads a
// set kept under one key, adds its own element, writes the set back and
// unlocks. If the lock is exclusive, no confirmed element is ever lost.
func LockSet(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	var wg sync.WaitGroup
	errs := make(chan error, cfg.Processes)
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			cli, err := client(cfg.Endpoints[p%len(cfg.Endpoints)], cfg.Timeout)
			if err != nil {
				errs <- err
				return
			}
			defer cli.Close()
			var session *concurrency.Session
			defer func() {
				if session != nil {
					session.Close()
				}
			}()
			for seq := 0; ctx.Err() == nil; seq++ {
				if session == nil || isDone(session) {
					sctx, scancel := context.WithTimeout(ctx, cfg.Timeout)
					s, err := concurrency.NewSession(cli, concurrency.WithTTL(cfg.TTL), concurrency.WithContext(sctx))
					scancel()
					if err != nil {
						time.Sleep(100 * time.Millisecond)
						continue
					}
					session = s
				}
				mutex := concurrency.NewMutex(session, "/scry/lock")
				lctx, lcancel := context.WithTimeout(ctx, cfg.Timeout)
				err := mutex.Lock(lctx)
				lcancel()
				if err != nil {
					continue
				}
				held := rec.Now()
				element := fmt.Sprintf("%d.%d", p, seq)
				add := history.Op{Process: p, Kind: "add", Value: element, Call: rec.Now()}
				octx, ocancel := context.WithTimeout(context.Background(), cfg.Timeout)
				resp, err := cli.Get(octx, setKey)
				if err != nil {
					ocancel()
					add.Outcome, add.Error, add.Return = history.Fail, err.Error(), rec.Now()
				} else {
					var set []string
					if len(resp.Kvs) > 0 {
						set = split(string(resp.Kvs[0].Value))
					}
					set = append(set, element)
					time.Sleep(cfg.Hold)
					_, err = cli.Put(octx, setKey, strings.Join(set, ","))
					ocancel()
					add.Outcome, add.Return = outcome(err), rec.Now()
					if err != nil {
						add.Error = err.Error()
					}
				}
				rec.Add(add)
				// The hold ends when the guarded write returns, not when the
				// unlock does: an unlock can stall on a paused member.
				rec.Add(history.Op{Process: p, Kind: "hold", Call: held, Return: add.Return, Outcome: history.OK})
				uctx, ucancel := context.WithTimeout(context.Background(), cfg.Timeout)
				mutex.Unlock(uctx)
				ucancel()
			}
		}(p)
	}
	wg.Wait()
	close(errs)
	return errors.Join(drain(errs)...)
}

// ReadSet reads the lock workload's set once the cluster is healthy again.
func ReadSet(ctx context.Context, endpoints []string, timeout time.Duration, rec *history.Recorder) error {
	var err error
	for attempt := 0; attempt < 10; attempt++ {
		for _, ep := range endpoints {
			cli, cerr := client(ep, timeout)
			if cerr != nil {
				err = cerr
				continue
			}
			op := history.Op{Process: -1, Kind: "read-set", Call: rec.Now()}
			octx, cancel := context.WithTimeout(ctx, timeout)
			resp, gerr := cli.Get(octx, setKey)
			cancel()
			cli.Close()
			op.Return = rec.Now()
			if gerr != nil {
				err = gerr
				continue
			}
			op.Outcome = history.OK
			if len(resp.Kvs) > 0 {
				op.Found, op.Read = true, string(resp.Kvs[0].Value)
			}
			rec.Add(op)
			return nil
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("final read failed: %w", err)
}

func isDone(s *concurrency.Session) bool {
	select {
	case <-s.Done():
		return true
	default:
		return false
	}
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// Elements of a set value, sorted.
func Elements(s string) []string {
	e := split(s)
	sort.Strings(e)
	return e
}

func drain(errs chan error) []error {
	var out []error
	for e := range errs {
		out = append(out, e)
	}
	return out
}

// Seed writes n keys, so checks that compare whole key spaces cover real data.
func Seed(ctx context.Context, endpoints []string, n int, timeout time.Duration) error {
	cli, err := client(endpoints[0], timeout)
	if err != nil {
		return err
	}
	defer cli.Close()
	for i := 0; i < n; i++ {
		octx, cancel := context.WithTimeout(ctx, timeout)
		_, err := cli.Put(octx, fmt.Sprintf("/scry/seed/%05d", i), fmt.Sprintf("v%d", i*7919%100003))
		cancel()
		if err != nil {
			return err
		}
	}
	return nil
}

// Bulk writes large values as fast as it can, so the members exchange a
// steady stream of bytes. It records nothing: it is load, not a check.
func Bulk(ctx context.Context, cfg Config, size int) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	var wg sync.WaitGroup
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			c, err := client(cfg.Endpoints[p%len(cfg.Endpoints)], cfg.Timeout)
			if err != nil {
				return
			}
			defer c.Close()
			val := make([]byte, size)
			rand.New(rand.NewSource(int64(p))).Read(val)
			for i := 0; ctx.Err() == nil; i++ {
				octx, ocancel := context.WithTimeout(ctx, cfg.Timeout)
				c.Put(octx, fmt.Sprintf("bulk/%d/%d", p, i%8), string(val))
				ocancel()
				if cfg.Think > 0 {
					time.Sleep(cfg.Think)
				}
			}
		}(p)
	}
	wg.Wait()
	return nil
}

// Fill writes mb MiB of data to distinct keys, so the cluster takes real
// time to reach its state: what a copy starts from and a booted cluster
// has to build again.
func Fill(ctx context.Context, cfg Config, mb int) error {
	const size = 16 << 10
	n := mb << 20 / size
	var wg sync.WaitGroup
	errs := make(chan error, cfg.Processes)
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			ep := cfg.Endpoints[p%len(cfg.Endpoints)]
			c, err := client(ep, cfg.Timeout)
			if err != nil {
				errs <- fmt.Errorf("connect %s: %w", ep, err)
				return
			}
			defer c.Close()
			val := make([]byte, size)
			rand.New(rand.NewSource(int64(p))).Read(val)
			for i := p; i < n; i += cfg.Processes {
				for try := 0; ; try++ {
					octx, cancel := context.WithTimeout(ctx, cfg.Timeout)
					_, err := c.Put(octx, fmt.Sprintf("warm/%06d", i), string(val))
					cancel()
					if err == nil {
						break
					}
					if try > 5 || ctx.Err() != nil {
						errs <- fmt.Errorf("put %d through %s: %w", i, ep, err)
						return
					}
				}
			}
		}(p)
	}
	wg.Wait()
	close(errs)
	return <-errs
}
