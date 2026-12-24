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
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/UEddy/scry/internal/history"
)

// The workloads below talk to a replicated SQLite store over its HTTP API:
// writes go to any member, which passes them to the leader; reads ask for a
// read level (SCRY_SQL_LEVEL, "linearizable" unless set), which the store
// documents as returning the latest committed state.

type sqlResult struct {
	Error        string          `json:"error"`
	RowsAffected int64           `json:"rows_affected"`
	Values       [][]interface{} `json:"values"`
}

type sqlClient struct {
	hc   *http.Client
	base string
}

func newSQL(endpoint string, timeout time.Duration) *sqlClient {
	return &sqlClient{hc: &http.Client{Timeout: timeout}, base: strings.TrimRight(endpoint, "/")}
}

// notSent says the request never reached the store (no connection was
// made), so a write certainly did not happen.
func notSent(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "connection refused") || strings.Contains(err.Error(), "no route to host"))
}

// writeOutcome is the outcome of a write that returned err.
func writeOutcome(err error) string {
	switch {
	case err == nil:
		return history.OK
	case notSent(err):
		return history.Fail
	}
	return history.Unknown
}

func sqlLevel() string {
	if l := os.Getenv("SCRY_SQL_LEVEL"); l != "" {
		return l
	}
	return "linearizable"
}

// exec runs one statement. A transport error or a non-200 answer is
// returned as err (the write may or may not have happened).
func (c *sqlClient) exec(ctx context.Context, stmt ...interface{}) (sqlResult, error) {
	body, _ := json.Marshal([][]interface{}{stmt})
	req, _ := http.NewRequestWithContext(ctx, "POST", c.base+"/db/execute", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c *sqlClient) query(ctx context.Context, level, q string, args ...interface{}) (sqlResult, error) {
	stmt := append([]interface{}{q}, args...)
	body, _ := json.Marshal([][]interface{}{stmt})
	req, _ := http.NewRequestWithContext(ctx, "POST", c.base+"/db/query?level="+url.QueryEscape(level), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c *sqlClient) do(req *http.Request) (sqlResult, error) {
	resp, err := c.hc.Do(req)
	if err != nil {
		return sqlResult{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return sqlResult{}, fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	var out struct {
		Results []sqlResult `json:"results"`
		Error   string      `json:"error"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return sqlResult{}, fmt.Errorf("bad answer %q: %v", b, err)
	}
	if out.Error != "" {
		return sqlResult{}, errors.New(out.Error)
	}
	if len(out.Results) != 1 {
		return sqlResult{}, fmt.Errorf("answer with %d results", len(out.Results))
	}
	r := out.Results[0]
	if r.Error != "" {
		return r, errors.New(r.Error)
	}
	return r, nil
}

const sqlSchema = "CREATE TABLE IF NOT EXISTS reg(k TEXT PRIMARY KEY, v TEXT); CREATE TABLE IF NOT EXISTS ins(v TEXT)"

// SQLUp makes the tables if they are missing and reads at the read level:
// the store is up when both answer.
func SQLUp(endpoints []string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var last error
	for _, e := range endpoints {
		c := newSQL(e, timeout)
		ok := true
		for _, s := range strings.Split(sqlSchema, "; ") {
			if _, err := c.exec(ctx, s); err != nil {
				last, ok = fmt.Errorf("%s: %w", e, err), false
				break
			}
		}
		if !ok {
			continue
		}
		if _, err := c.query(ctx, sqlLevel(), "SELECT count(*) FROM reg"); err != nil {
			last = fmt.Errorf("%s: %w", e, err)
			continue
		}
		return nil
	}
	if last == nil {
		last = errors.New("no endpoints")
	}
	return last
}

func sqlWait(ctx context.Context, endpoints []string, timeout time.Duration) error {
	deadline := time.Now().Add(30 * time.Second)
	for {
		err := SQLUp(endpoints, timeout)
		if err == nil || time.Now().After(deadline) || ctx.Err() != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// SQLRegister reads, writes and compares-and-sets keys of one table, with
// unique values, for the same linearizability checker as the other stores.
func SQLRegister(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	if err := sqlWait(ctx, cfg.Endpoints, cfg.Timeout); err != nil {
		return err
	}
	level := sqlLevel()
	var wg sync.WaitGroup
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			c := newSQL(cfg.Endpoints[p%len(cfg.Endpoints)], cfg.Timeout)
			rng := rand.New(rand.NewSource(cfg.Seed*1000 + int64(p)))
			last := map[string]*string{}
			for seq := 0; ctx.Err() == nil; seq++ {
				key := fmt.Sprintf("r%d.%d", cfg.Seed, rng.Intn(cfg.Keys)) // fresh keys for each seed
				value := fmt.Sprintf("%d.%d.%d", cfg.Seed, p, seq)
				op := history.Op{Process: p, Key: key, Call: rec.Now()}
				switch r := rng.Intn(10); {
				case r < 4:
					op.Kind = "get"
					res, err := c.query(ctx, level, "SELECT v FROM reg WHERE k = ?", key)
					switch {
					case err != nil:
						op.Outcome, op.Error = history.Fail, err.Error()
					case len(res.Values) == 0:
						op.Outcome = history.OK
						delete(last, key)
					default:
						v := fmt.Sprint(res.Values[0][0])
						op.Outcome, op.Found, op.Read = history.OK, true, v
						last[key] = &v
					}
				case r < 7 || last[key] == nil:
					op.Kind, op.Value = "put", value
					_, err := c.exec(ctx, "INSERT OR REPLACE INTO reg(k, v) VALUES(?, ?)", key, value)
					if op.Outcome = writeOutcome(err); err != nil {
						op.Error = err.Error()
					}
				default:
					op.Kind, op.Value, op.Expect = "cas", value, *last[key]
					res, err := c.exec(ctx, "UPDATE reg SET v = ? WHERE k = ? AND v = ?", value, key, *last[key])
					switch {
					case err != nil:
						op.Outcome, op.Error = writeOutcome(err), err.Error()
					case res.RowsAffected == 1:
						op.Outcome = history.OK
					default:
						op.Outcome = history.Fail // applied, and nothing matched
					}
				}
				op.Return = rec.Now()
				if ctx.Err() != nil && op.Outcome != history.OK && op.Kind == "get" {
					continue // cut short by the end of the run, not by the store
				}
				rec.Add(op)
				if cfg.Think > 0 {
					time.Sleep(cfg.Think)
				}
				if op.Error != "" {
					time.Sleep(100 * time.Millisecond) // do not spin on a member that is down
				}
			}
		}(p)
	}
	wg.Wait()
	return nil
}

// SQLAdd inserts unique values; every one confirmed must be read back at
// the end.
func SQLAdd(ctx context.Context, cfg Config, rec *history.Recorder) error {
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()
	if err := sqlWait(ctx, cfg.Endpoints, cfg.Timeout); err != nil {
		return err
	}
	var wg sync.WaitGroup
	for p := 0; p < cfg.Processes; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			c := newSQL(cfg.Endpoints[p%len(cfg.Endpoints)], cfg.Timeout)
			for i := 0; ctx.Err() == nil; i++ {
				v := fmt.Sprintf("%d-%d-%d", cfg.Seed, p, i)
				op := history.Op{Process: p, Kind: "add", Value: v, Call: rec.Now()}
				_, err := c.exec(ctx, "INSERT INTO ins(v) VALUES(?)", v)
				op.Return = rec.Now()
				if op.Outcome = writeOutcome(err); err != nil {
					op.Error = err.Error()
				}
				rec.Add(op)
				if cfg.Think > 0 {
					time.Sleep(cfg.Think)
				}
				if err != nil {
					time.Sleep(100 * time.Millisecond)
				}
			}
		}(p)
	}
	wg.Wait()
	return nil
}

// SQLRead reads every inserted value through the log ("strong"), retrying
// while the cluster recovers, and records them as one read-set.
func SQLRead(ctx context.Context, endpoints []string, timeout time.Duration, rec *history.Recorder) error {
	op := history.Op{Kind: "read-set", Call: rec.Now()}
	var vals []string
	var err error
	for try := 0; try < 10*len(endpoints); try++ {
		var res sqlResult
		res, err = newSQL(endpoints[try%len(endpoints)], timeout).query(ctx, "strong", "SELECT v FROM ins")
		if err == nil {
			vals = vals[:0]
			for _, row := range res.Values {
				vals = append(vals, fmt.Sprint(row[0]))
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
