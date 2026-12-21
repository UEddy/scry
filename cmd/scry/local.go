package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/UEddy/scry/internal/history"
	"github.com/UEddy/scry/internal/probe"
	"github.com/UEddy/scry/internal/workload"
)

// localCmd runs three store processes on this host and pauses them with
// SIGSTOP while a workload runs, for developing the workloads and checkers
// without virtual machines.
func localCmd(args []string) error {
	fs := flag.NewFlagSet("local", flag.ExitOnError)
	cfg, _ := workloadFlags(fs)
	etcdBin := fs.String("etcd", "etcd", "etcd binary")
	dir := fs.String("dir", "", "working directory; a new temporary one, unless given")
	kind := fs.String("workload", "lockset", "register or lockset")
	pause := fs.Duration("pause", 5*time.Second, "how long each pause lasts")
	every := fs.Duration("every", 8*time.Second, "time between pauses")
	fs.Parse(args)
	if *dir == "" {
		d, err := os.MkdirTemp("", "scry-local-")
		if err != nil {
			return err
		}
		*dir = d
	}

	var cluster []string
	for i := 1; i <= 3; i++ {
		cluster = append(cluster, fmt.Sprintf("n%d=http://127.0.0.1:%d", i, 23800+i))
		cfg.Endpoints = append(cfg.Endpoints, fmt.Sprintf("http://127.0.0.1:%d", 23790+i))
	}
	var procs []*exec.Cmd
	for i := 1; i <= 3; i++ {
		cmd := exec.Command(*etcdBin,
			"--name", fmt.Sprintf("n%d", i),
			"--data-dir", filepath.Join(*dir, fmt.Sprintf("n%d", i)),
			"--listen-client-urls", cfg.Endpoints[i-1], "--advertise-client-urls", cfg.Endpoints[i-1],
			"--listen-peer-urls", fmt.Sprintf("http://127.0.0.1:%d", 23800+i),
			"--initial-advertise-peer-urls", fmt.Sprintf("http://127.0.0.1:%d", 23800+i),
			"--initial-cluster", strings.Join(cluster, ","), "--initial-cluster-state", "new",
			"--initial-cluster-token", "scry-local")
		logf, _ := os.Create(filepath.Join(*dir, fmt.Sprintf("n%d.log", i)))
		cmd.Stdout, cmd.Stderr = logf, logf
		if err := cmd.Start(); err != nil {
			return err
		}
		procs = append(procs, cmd)
	}
	defer func() {
		for _, p := range procs {
			p.Process.Signal(syscall.SIGCONT)
			p.Process.Kill()
			p.Wait()
		}
	}()
	ctx := context.Background()
	c, took, ok := probe.Wait(ctx, cfg.Endpoints, 30*time.Second)
	if !ok {
		return fmt.Errorf("cluster not healthy: %+v", c)
	}
	fmt.Printf("cluster healthy after %v, leader %x\n", took.Round(time.Millisecond), c.Leader)

	rec, err := history.Create(filepath.Join(*dir, "history.jsonl"))
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	wctx, cancel := context.WithCancel(ctx)
	wg.Add(1)
	go func() {
		defer wg.Done()
		rng := rand.New(rand.NewSource(cfg.Seed))
		for {
			select {
			case <-wctx.Done():
				return
			case <-time.After(*every):
			}
			n := rng.Intn(3)
			procs[n].Process.Signal(syscall.SIGSTOP)
			fmt.Printf("%s pause n%d for %v\n", time.Now().Format("15:04:05"), n+1, *pause)
			time.Sleep(*pause)
			procs[n].Process.Signal(syscall.SIGCONT)
		}
	}()
	switch *kind {
	case "register":
		err = workload.Register(ctx, *cfg, rec)
	default:
		err = workload.LockSet(ctx, *cfg, rec)
	}
	cancel()
	wg.Wait()
	if err != nil {
		return err
	}
	if _, _, ok := probe.Wait(ctx, cfg.Endpoints, 30*time.Second); !ok {
		return fmt.Errorf("cluster did not recover")
	}
	if *kind == "lockset" {
		if err := workload.ReadSet(ctx, cfg.Endpoints, cfg.Timeout, rec); err != nil {
			return err
		}
	}
	rec.Close()
	v, err := checkHistory(filepath.Join(*dir, "history.jsonl"), time.Minute)
	if err != nil {
		return err
	}
	out, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(out))
	fmt.Println("dir:", *dir)
	return nil
}
