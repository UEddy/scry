package workload

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/history"
	"github.com/nats-io/nats.go"
)

// The stream workloads use the same history as the lock workload: every
// publish is an add of a unique value, and the final read is one read-set of
// every value the stream holds, so the same checker finds confirmed
// publishes that are gone.

const streamName, streamSubject = "scry", "scry.v"

func streamConn(urls []string, timeout time.Duration) (nats.JetStreamContext, *nats.Conn, error) {
	nc, err := nats.Connect(strings.Join(urls, ","), nats.Timeout(timeout), nats.MaxReconnects(-1), nats.ReconnectWait(100*time.Millisecond))
	if err != nil {
		return nil, nil, err
	}
	js, err := nc.JetStream(nats.MaxWait(timeout))
	if err != nil {
		nc.Close()
		return nil, nil, err
	}
	return js, nc, nil
}

// StreamPub makes the stream (three replicas, on disk) if it is not there
// and publishes unique values from several processes, each waiting for the
// stream's acknowledgement.
func StreamPub(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	js, nc, err := streamConn(cfg.Endpoints, cfg.Timeout)
	if err != nil {
		return err
	}
	if _, err := js.StreamInfo(streamName); err != nil {
		if _, err := js.AddStream(&nats.StreamConfig{Name: streamName, Subjects: []string{streamSubject}, Replicas: 3, Storage: nats.FileStorage}); err != nil {
			nc.Close()
			return fmt.Errorf("make stream: %w", err)
		}
	}
	nc.Close()
	var wg sync.WaitGroup
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			js, nc, err := streamConn(cfg.Endpoints, cfg.Timeout)
			if err != nil {
				return
			}
			defer nc.Close()
			for i := 0; ctx.Err() == nil; i++ {
				v := fmt.Sprintf("%d-%d-%d", cfg.Seed, p, i)
				op := history.Op{Process: p, Kind: "add", Value: v, Call: rec.Now()}
				_, err := js.Publish(streamSubject, []byte(v), nats.AckWait(cfg.Timeout))
				op.Return = rec.Now()
				switch {
				case err == nil:
					op.Outcome = history.OK
				case err == nats.ErrTimeout || err == context.DeadlineExceeded || strings.Contains(err.Error(), "timeout"):
					op.Outcome, op.Error = history.Unknown, err.Error()
				default:
					op.Outcome, op.Error = history.Unknown, err.Error() // a publish refused late may still be stored
				}
				rec.Add(op)
				if cfg.Think > 0 {
					time.Sleep(cfg.Think)
				}
			}
		}(p)
	}
	wg.Wait()
	return nil
}

// StreamRead reads every message the stream holds, retrying while the
// cluster recovers, and records them as one read-set.
func StreamRead(ctx context.Context, endpoints []string, timeout time.Duration, rec *history.Recorder) error {
	op := history.Op{Kind: "read-set", Call: rec.Now()}
	var vals []string
	var err error
	for try := 0; try < 10; try++ {
		vals, err = readAll(endpoints, timeout)
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	op.Return = rec.Now()
	if err != nil {
		op.Outcome, op.Error = history.Fail, err.Error()
	} else {
		sort.Strings(vals)
		op.Outcome, op.Read = history.OK, strings.Join(vals, ",")
	}
	rec.Add(op)
	return err
}

func readAll(endpoints []string, timeout time.Duration) ([]string, error) {
	js, nc, err := streamConn(endpoints, timeout)
	if err != nil {
		return nil, err
	}
	defer nc.Close()
	info, err := js.StreamInfo(streamName)
	if err != nil {
		return nil, fmt.Errorf("stream: %w", err)
	}
	var vals []string
	for seq := info.State.FirstSeq; seq <= info.State.LastSeq && info.State.Msgs > 0; seq++ {
		m, err := js.GetMsg(streamName, seq)
		if err != nil {
			if err == nats.ErrMsgNotFound {
				continue
			}
			return nil, fmt.Errorf("message %d: %w", seq, err)
		}
		vals = append(vals, string(m.Data))
	}
	return vals, nil
}

// StreamUp says whether the stream answers within timeout.
func StreamUp(endpoints []string, timeout time.Duration) error {
	js, nc, err := streamConn(endpoints, timeout)
	if err != nil {
		return err
	}
	defer nc.Close()
	_, err = js.AccountInfo()
	return err
}
