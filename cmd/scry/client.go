package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/UEddy/scry/internal/cluster"
	"github.com/UEddy/scry/internal/history"
	"github.com/UEddy/scry/internal/probe"
	"github.com/UEddy/scry/internal/workload"
)

func workloadFlags(fs *flag.FlagSet) (*workload.Config, *string) {
	cfg := &workload.Config{}
	endpoints := fs.String("endpoints", cluster.Endpoints, "etcd client URLs, comma separated")
	fs.IntVar(&cfg.Processes, "processes", 6, "concurrent client processes")
	fs.IntVar(&cfg.Keys, "keys", 4, "register keys")
	fs.DurationVar(&cfg.Duration, "duration", 30*time.Second, "how long to run")
	fs.DurationVar(&cfg.Timeout, "timeout", 5*time.Second, "per-operation timeout")
	fs.IntVar(&cfg.TTL, "ttl", 2, "lock lease TTL in seconds")
	fs.DurationVar(&cfg.Hold, "hold", 200*time.Millisecond, "lock workload: work done while holding the lock")
	fs.DurationVar(&cfg.Think, "think", 0, "pause between one process's operations")
	fs.Int64Var(&cfg.Seed, "seed", 1, "random seed")
	return cfg, endpoints
}

func clientCmd(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("client needs register, lockset or readset")
	}
	kind := args[0]
	fs := flag.NewFlagSet("client", flag.ExitOnError)
	cfg, endpoints := workloadFlags(fs)
	out := fs.String("out", "history.jsonl", "history file")
	size := fs.Int("size", 32<<10, "bulk: bytes per value")
	mb := fs.Int("mb", 256, "fill: MiB to write")
	level := fs.String("level", "", "sqlregister: the read level to ask for")
	fs.Parse(args[1:])
	if *level != "" {
		os.Setenv("SCRY_SQL_LEVEL", *level)
	}
	cfg.Endpoints = strings.Split(*endpoints, ",")

	if kind == "fill" {
		return workload.Fill(context.Background(), *cfg, *mb)
	}
	if kind == "bulk" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return workload.Bulk(ctx, *cfg, *size)
	}
	rec, err := history.Create(*out)
	if err != nil {
		return err
	}
	defer rec.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Flush often: the machine may be paused, captured or stopped at any time.
	go func() {
		for range time.Tick(500 * time.Millisecond) {
			rec.Flush()
		}
	}()
	switch kind {
	case "register":
		return workload.Register(ctx, *cfg, rec)
	case "lockset":
		return workload.LockSet(ctx, *cfg, rec)
	case "seed":
		return workload.Seed(ctx, cfg.Endpoints, cfg.Keys, cfg.Timeout)
	case "streampub":
		return workload.StreamPub(ctx, *cfg, rec)
	case "kvregister":
		return workload.KVRegister(ctx, *cfg, rec)
	case "sqlregister":
		return workload.SQLRegister(ctx, *cfg, rec)
	case "sqladd":
		return workload.SQLAdd(ctx, *cfg, rec)
	case "baoregister":
		return workload.BaoRegister(ctx, *cfg, rec)
	case "baoadd":
		return workload.BaoAdd(ctx, *cfg, rec)
	case "baoread":
		return workload.BaoRead(ctx, cfg.Endpoints, cfg.Timeout, rec)
	case "sqlread":
		return workload.SQLRead(ctx, cfg.Endpoints, cfg.Timeout, rec)
	case "streamread":
		return workload.StreamRead(ctx, cfg.Endpoints, cfg.Timeout, rec)
	case "readset":
		return workload.ReadSet(ctx, cfg.Endpoints, cfg.Timeout, rec)
	}
	return fmt.Errorf("unknown workload %q", kind)
}

func probeCmd(args []string) error {
	fs := flag.NewFlagSet("probe", flag.ExitOnError)
	endpoints := fs.String("endpoints", cluster.Endpoints, "client URLs, comma separated")
	within := fs.Duration("within", 5*time.Second, "how long to wait for a healthy cluster")
	hashAt := fs.Int64("hash-at", 0, "only ask each member for its hash at this revision")
	isNats := fs.Bool("nats", false, "the cluster is nats: healthy once JetStream answers")
	isSQL := fs.Bool("sql", false, "the cluster is the replicated SQLite store: healthy once a read at the read level answers")
	isBao := fs.Bool("bao", false, "the cluster is the secrets store: set it up if new, healthy once a read answers")
	fs.Parse(args)
	if *isNats || *isSQL || *isBao {
		up := workload.StreamUp
		if *isSQL {
			up = workload.SQLUp
		}
		if *isBao {
			up = workload.BaoUp
		}
		start := time.Now()
		var err error
		for time.Since(start) < *within {
			if err = up(strings.Split(*endpoints, ","), time.Second); err == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		return json.NewEncoder(os.Stdout).Encode(struct {
			Healthy bool   `json:"healthy"`
			TookMS  int64  `json:"took_ms"`
			Error   string `json:"error,omitempty"`
		}{err == nil, time.Since(start).Milliseconds(), fmt.Sprint(err)})
	}
	if *hashAt > 0 {
		return json.NewEncoder(os.Stdout).Encode(probe.HashAt(context.Background(), strings.Split(*endpoints, ","), *hashAt, 20*time.Second))
	}
	eps := strings.Split(*endpoints, ",")
	start := time.Now()
	ready, _ := probe.Ready(context.Background(), eps, *within)
	c, _, ok := probe.Wait(context.Background(), eps, *within-ready)
	return json.NewEncoder(os.Stdout).Encode(struct {
		Healthy bool          `json:"healthy"`
		TookMS  int64         `json:"took_ms"`
		ReadyMS int64         `json:"ready_ms"`
		Cluster probe.Cluster `json:"cluster"`
	}{ok, time.Since(start).Milliseconds(), ready.Milliseconds(), c})
}
