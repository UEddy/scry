package workload

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/history"
	"github.com/nats-io/nats.go"
)

// KVRegister is the register workload on JetStream's key-value store: a
// bucket of three replicas on disk, read through the stream's leader (no
// direct reads from followers, which may lag by design). Reads, puts, and
// compare-and-set by revision, which with unique values is compare-and-set
// by value; the same linearizability checker as for etcd.
func KVRegister(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	js, nc, err := streamConn(cfg.Endpoints, cfg.Timeout)
	if err != nil {
		return err
	}
	kv, err := bucket(ctx, js, cfg.Timeout)
	nc.Close()
	if err != nil {
		return err
	}
	_ = kv
	var wg sync.WaitGroup
	errs := make(chan error, cfg.Processes)
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			js, nc, err := streamConn(rotate(cfg.Endpoints, p), cfg.Timeout)
			if err != nil {
				errs <- err
				return
			}
			defer nc.Close()
			kv, err := js.KeyValue(kvBucket)
			if err != nil {
				errs <- err
				return
			}
			rng := rand.New(rand.NewSource(cfg.Seed + int64(p)))
			type seen struct {
				value string
				rev   uint64
				found bool
			}
			last := map[string]seen{}
			for seq := 0; ctx.Err() == nil; seq++ {
				key := "r" + strconv.Itoa(rng.Intn(cfg.Keys))
				value := fmt.Sprintf("%d.%d", p, seq)
				op := history.Op{Process: p, Key: key}
				op.Call = rec.Now()
				switch r := rng.Intn(10); {
				case r < 4:
					op.Kind = "get"
					e, err := kv.Get(key)
					switch {
					case errors.Is(err, nats.ErrKeyNotFound):
						op.Outcome = history.OK
						last[key] = seen{}
					case err != nil:
						op.Outcome, op.Error = history.Fail, err.Error()
					default:
						op.Outcome, op.Found, op.Read = history.OK, true, string(e.Value())
						last[key] = seen{string(e.Value()), e.Revision(), true}
					}
				case r < 7:
					op.Kind, op.Value = "put", value
					_, err := kv.Put(key, []byte(value))
					op.Outcome = outcome(err)
					if err != nil {
						op.Error = err.Error()
					}
				case !last[key].found:
					// Nothing read yet to compare with: a plain put.
					op.Kind, op.Value = "put", value
					_, err := kv.Put(key, []byte(value))
					op.Outcome = outcome(err)
					if err != nil {
						op.Error = err.Error()
					}
				default:
					s := last[key]
					op.Kind, op.Value, op.Expect = "cas", value, s.value
					_, err := kv.Update(key, []byte(value), s.rev)
					switch {
					case err == nil:
						op.Outcome = history.OK
					case isWrongRevision(err):
						op.Outcome = history.Fail
					default:
						op.Outcome, op.Error = history.Unknown, err.Error()
					}
				}
				op.Return = rec.Now()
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

const kvBucket = "scrykv"

func bucket(ctx context.Context, js nats.JetStreamContext, timeout time.Duration) (nats.KeyValue, error) {
	deadline := time.Now().Add(30 * time.Second)
	for {
		kv, err := js.KeyValue(kvBucket)
		if err == nil {
			return kv, nil
		}
		_, err = js.CreateKeyValue(&nats.KeyValueConfig{Bucket: kvBucket, Replicas: kvReplicas(), Storage: nats.FileStorage, History: 1})
		if err == nil {
			// Reads go to the stream's leader: direct reads may be served by
			// any replica and are not meant to be up to date.
			si, ierr := js.StreamInfo("KV_" + kvBucket)
			if ierr == nil {
				cfg := si.Config
				cfg.AllowDirect = false
				_, err = js.UpdateStream(&cfg)
			} else {
				err = ierr
			}
		}
		if err == nil {
			return js.KeyValue(kvBucket)
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return nil, err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// isWrongRevision says the server refused a compare-and-set because the
// key was not at the revision (or was there, for a create): a definite no.
func isWrongRevision(err error) bool {
	if strings.Contains(err.Error(), "wrong last sequence") {
		return true
	}
	var api *nats.APIError
	if errors.As(err, &api) {
		return api.ErrorCode == nats.JSErrCodeStreamWrongLastSequence || errors.Is(err, nats.ErrKeyExists)
	}
	return errors.Is(err, nats.ErrKeyExists)
}

func rotate(eps []string, p int) []string {
	out := append([]string(nil), eps[p%len(eps):]...)
	return append(out, eps[:p%len(eps)]...)
}

func kvReplicas() int {
	if os.Getenv("SCRY_KV_R1") != "" {
		return 1
	}
	return 3
}
