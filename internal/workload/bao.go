package workload

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/history"
)

// The workloads below talk to a secrets store over its HTTP API: a
// versioned key-value engine kept in its own Raft log. Every request is
// served by the active member (standbys pass it on), and a write can ask
// to happen only if the key is still at a version (check-and-set). The
// root token made when the cluster is first set up is kept in tokenFile on
// the client's machine, which every copy inherits.

var tokenFile = func() string {
	if f := os.Getenv("SCRY_TOKEN_FILE"); f != "" {
		return f
	}
	return "/bao.token"
}()

// UnsealFile keeps the one key share of a store sealed with key shares.
var UnsealFile = func() string {
	if f := os.Getenv("SCRY_UNSEAL_FILE"); f != "" {
		return f
	}
	return "/bao.unseal"
}()

// Unseal gives a sealed member its key share, and says whether it is
// unsealed after.
func Unseal(ctx context.Context, c *baoClient, key string) bool {
	st, err := c.call(ctx, "GET", "/v1/sys/seal-status", nil)
	if err != nil {
		return false
	}
	if sealed, _ := st.Body["sealed"].(bool); !sealed {
		return true
	}
	a, err := c.call(ctx, "PUT", "/v1/sys/unseal", map[string]interface{}{"key": strings.TrimSpace(key)})
	if err != nil {
		return false
	}
	sealed, _ := a.Body["sealed"].(bool)
	return !sealed
}

// UnsealLoop runs on a member: whenever its store is sealed (after it was
// started again), it gives it the key share in keyFile, once that is there.
func UnsealLoop(addr, keyFile string) {
	c := newBao(addr, 2*time.Second)
	for {
		if key, err := os.ReadFile(keyFile); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			Unseal(ctx, c, string(key))
			cancel()
		}
		time.Sleep(100 * time.Millisecond)
	}
}

type baoClient struct {
	hc    *http.Client
	base  string
	token string
}

func newBao(endpoint string, timeout time.Duration) *baoClient {
	tok, _ := os.ReadFile(tokenFile)
	return &baoClient{hc: &http.Client{Timeout: timeout}, base: strings.TrimRight(endpoint, "/"), token: strings.TrimSpace(string(tok))}
}

type baoAnswer struct {
	Status int
	Body   map[string]interface{}
	Errors []string
}

func (c *baoClient) call(ctx context.Context, method, path string, body interface{}) (baoAnswer, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if c.token != "" {
		req.Header.Set("X-Vault-Token", c.token)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return baoAnswer{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	a := baoAnswer{Status: resp.StatusCode}
	if len(b) > 0 {
		var m map[string]interface{}
		if json.Unmarshal(b, &m) == nil {
			a.Body = m
			if es, ok := m["errors"].([]interface{}); ok {
				for _, e := range es {
					a.Errors = append(a.Errors, fmt.Sprint(e))
				}
			}
		}
	}
	return a, nil
}

func (a baoAnswer) err() error {
	if a.Status/100 == 2 {
		return nil
	}
	return fmt.Errorf("%d %s", a.Status, strings.Join(a.Errors, "; "))
}

// BaoUp sets the cluster up the first time it is asked (initialise, keep
// the root token, mount the key-value engine), then says whether a read
// through it answers.
func BaoUp(endpoints []string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if _, err := os.Stat(tokenFile); err != nil {
		// Set up once, through the first member only, and wait as long as
		// it takes: an answer lost here would lose the only root token.
		ictx, icancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer icancel()
		c := newBao(endpoints[0], 2*time.Minute)
		h, err := c.call(ictx, "GET", "/v1/sys/health", nil)
		if err != nil {
			return err
		}
		if init, _ := h.Body["initialized"].(bool); init {
			return errors.New("the cluster is set up, but its token is not here")
		}
		// A store with a key-share seal (Vault) is set up with one share,
		// kept beside the token; one with its own seal needs none.
		st, err := c.call(ictx, "GET", "/v1/sys/seal-status", nil)
		if err != nil {
			return err
		}
		req := map[string]interface{}{}
		shamir := st.Body["type"] == "shamir"
		if shamir {
			req = map[string]interface{}{"secret_shares": 1, "secret_threshold": 1}
		}
		a, err := c.call(ictx, "PUT", "/v1/sys/init", req)
		if err != nil {
			return err
		}
		tok, _ := a.Body["root_token"].(string)
		if tok == "" {
			return fmt.Errorf("init: %v", a.err())
		}
		if shamir {
			ks, _ := a.Body["keys_base64"].([]interface{})
			if len(ks) != 1 {
				return fmt.Errorf("init: %d key shares", len(ks))
			}
			if err := os.WriteFile(UnsealFile, []byte(fmt.Sprint(ks[0])), 0o600); err != nil {
				return err
			}
		}
		if err := os.WriteFile(tokenFile, []byte(tok), 0o600); err != nil {
			return err
		}
	}
	if key, err := os.ReadFile(UnsealFile); err == nil {
		for _, e := range endpoints {
			Unseal(ctx, newBao(e, timeout), string(key))
		}
	}
	var last error
	for _, e := range endpoints {
		c := newBao(e, timeout)
		a, err := c.call(ctx, "POST", "/v1/sys/mounts/kv", map[string]interface{}{"type": "kv", "options": map[string]string{"version": "2"}})
		if err != nil {
			last = err
			continue
		}
		if a.err() != nil && !strings.Contains(strings.Join(a.Errors, " "), "already in use") {
			last = fmt.Errorf("%s: mount: %v", e, a.err())
			continue
		}
		a, err = c.call(ctx, "GET", "/v1/kv/data/up", nil)
		if err != nil {
			last = err
			continue
		}
		if a.Status != 200 && a.Status != 404 {
			last = fmt.Errorf("%s: read: %v", e, a.err())
			continue
		}
		return nil
	}
	if last == nil {
		last = errors.New("no endpoints")
	}
	return last
}

func baoWait(ctx context.Context, endpoints []string, timeout time.Duration) error {
	deadline := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(tokenFile); err == nil {
			if err := BaoUp(endpoints, timeout); err == nil {
				return nil
			} else if time.Now().After(deadline) || ctx.Err() != nil {
				return err
			}
		} else if time.Now().After(deadline) || ctx.Err() != nil {
			return errors.New("the cluster was never set up: no token")
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func baoVersion(a baoAnswer) (string, float64, bool) {
	d, _ := a.Body["data"].(map[string]interface{})
	inner, _ := d["data"].(map[string]interface{})
	meta, _ := d["metadata"].(map[string]interface{})
	v, ok := inner["v"].(string)
	ver, _ := meta["version"].(float64)
	return v, ver, ok
}

// BaoRegister reads, writes and checks-and-sets keys by version, with
// unique values, for the linearizability checker.
func BaoRegister(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	if err := baoWait(ctx, cfg.Endpoints, cfg.Timeout); err != nil {
		return err
	}
	var wg sync.WaitGroup
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			c := newBao(cfg.Endpoints[p%len(cfg.Endpoints)], cfg.Timeout)
			rng := rand.New(rand.NewSource(cfg.Seed*1000 + int64(p)))
			type seen struct {
				value string
				ver   float64
			}
			last := map[string]*seen{}
			for seq := 0; ctx.Err() == nil; seq++ {
				key := fmt.Sprintf("r%d.%d", cfg.Seed, rng.Intn(cfg.Keys)) // fresh keys for each seed
				value := fmt.Sprintf("%d.%d.%d", cfg.Seed, p, seq)
				op := history.Op{Process: p, Key: key, Call: rec.Now()}
				switch r := rng.Intn(10); {
				case r < 4:
					op.Kind = "get"
					a, err := c.call(ctx, "GET", "/v1/kv/data/"+key, nil)
					switch {
					case err != nil:
						op.Outcome, op.Error = history.Fail, err.Error()
					case a.Status == 404 && len(a.Errors) == 0:
						op.Outcome = history.OK
						delete(last, key)
					case a.Status == 200:
						v, ver, ok := baoVersion(a)
						if !ok {
							op.Outcome, op.Error = history.Fail, "no value in the answer"
							break
						}
						op.Outcome, op.Found, op.Read = history.OK, true, v
						last[key] = &seen{v, ver}
					default:
						op.Outcome, op.Error = history.Fail, a.err().Error()
					}
				case r < 7 || last[key] == nil:
					op.Kind, op.Value = "put", value
					a, err := c.call(ctx, "POST", "/v1/kv/data/"+key, map[string]interface{}{"data": map[string]string{"v": value}})
					op.Outcome, op.Error = baoWrite(a, err)
				default:
					s := last[key]
					op.Kind, op.Value, op.Expect = "cas", value, s.value
					a, err := c.call(ctx, "POST", "/v1/kv/data/"+key, map[string]interface{}{
						"options": map[string]interface{}{"cas": s.ver}, "data": map[string]string{"v": value}})
					op.Outcome, op.Error = baoWrite(a, err)
					if err == nil && a.Status == 400 && strings.Contains(strings.Join(a.Errors, " "), "check-and-set parameter did not match") {
						op.Outcome, op.Error = history.Fail, ""
					}
				}
				op.Return = rec.Now()
				if ctx.Err() != nil && op.Outcome != history.OK && op.Kind == "get" {
					continue
				}
				rec.Add(op)
				if cfg.Think > 0 {
					time.Sleep(cfg.Think)
				}
				if op.Error != "" {
					time.Sleep(100 * time.Millisecond)
				}
			}
		}(p)
	}
	wg.Wait()
	return nil
}

// baoWrite is the outcome of a write: confirmed on a 2xx, certainly not
// done when no connection was made, and unknown otherwise (a member may
// have passed it on, or the log may hold it, before the answer was lost).
func baoWrite(a baoAnswer, err error) (string, string) {
	switch {
	case err != nil:
		return writeOutcome(err), err.Error()
	case a.Status/100 == 2:
		return history.OK, ""
	}
	return history.Unknown, a.err().Error()
}

// BaoAdd writes unique keys; every one confirmed must be listed at the end.
func BaoAdd(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	if err := baoWait(ctx, cfg.Endpoints, cfg.Timeout); err != nil {
		return err
	}
	var wg sync.WaitGroup
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			c := newBao(cfg.Endpoints[p%len(cfg.Endpoints)], cfg.Timeout)
			for i := 0; ctx.Err() == nil; i++ {
				v := fmt.Sprintf("%d-%d-%d", cfg.Seed, p, i)
				op := history.Op{Process: p, Kind: "add", Value: v, Call: rec.Now()}
				a, err := c.call(ctx, "POST", "/v1/kv/data/ins/"+v, map[string]interface{}{"data": map[string]string{"v": v}})
				op.Return = rec.Now()
				op.Outcome, op.Error = baoWrite(a, err)
				rec.Add(op)
				if cfg.Think > 0 {
					time.Sleep(cfg.Think)
				}
				if op.Error != "" {
					time.Sleep(100 * time.Millisecond)
				}
			}
		}(p)
	}
	wg.Wait()
	return nil
}

// BaoRead lists every added key, retrying while the cluster recovers.
func BaoRead(ctx context.Context, endpoints []string, timeout time.Duration, rec *history.Recorder) error {
	op := history.Op{Kind: "read-set", Call: rec.Now()}
	var vals []string
	var err error
	for try := 0; try < 10*len(endpoints); try++ {
		var a baoAnswer
		a, err = newBao(endpoints[try%len(endpoints)], timeout).call(ctx, "LIST", "/v1/kv/metadata/ins", nil)
		if err == nil && a.Status == 404 && len(a.Errors) == 0 {
			vals = nil
			break
		}
		if err == nil {
			err = a.err()
		}
		if err == nil {
			d, _ := a.Body["data"].(map[string]interface{})
			ks, _ := d["keys"].([]interface{})
			vals = vals[:0]
			for _, k := range ks {
				vals = append(vals, fmt.Sprint(k))
			}
			break
		}
		time.Sleep(time.Second)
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
