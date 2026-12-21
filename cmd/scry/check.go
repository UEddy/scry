package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/UEddy/scry/internal/check"
	"github.com/UEddy/scry/internal/history"
)

type verdict struct {
	History  string                `json:"history"`
	Register *check.RegisterResult `json:"register,omitempty"`
	LockSet  *check.LockSetResult  `json:"lockset,omitempty"`
}

func checkHistory(path string, limit time.Duration) (verdict, error) {
	ops, err := history.ReadFile(path)
	if err != nil {
		return verdict{}, err
	}
	v := verdict{History: path}
	var reg, lock bool
	for _, op := range ops {
		switch op.Kind {
		case "get", "put", "cas":
			reg = true
		case "add", "read-set", "hold":
			lock = true
		}
	}
	if reg {
		r, err := check.Register(ops, limit, path+".html")
		if err != nil {
			return v, err
		}
		v.Register = &r
	}
	if lock {
		r := check.LockSet(ops)
		v.LockSet = &r
	}
	return v, nil
}

func checkCmd(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	limit := fs.Duration("limit", time.Minute, "longest to spend on one history check")
	fs.Parse(args)
	enc := json.NewEncoder(os.Stdout)
	for _, path := range fs.Args() {
		v, err := checkHistory(path, *limit)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		enc.Encode(v)
	}
	return nil
}
