package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/UEddy/scry/internal/cluster"
	"github.com/UEddy/scry/internal/plat"
)

// cleanCmd removes everything an earlier run left behind: every machine,
// point, disk and network whose name starts with the prefix runs use.
func cleanCmd(args []string) error {
	fs := flag.NewFlagSet("clean", flag.ExitOnError)
	prefix := fs.String("prefix", "scry", "remove what has a name starting with this")
	fs.Parse(args)
	ctx := context.Background()
	l := &cluster.Ledger{}
	list := func(kind, field string) ([]string, error) {
		out, err := plat.Run(ctx, kind, "list", "--json")
		if err != nil {
			return nil, err
		}
		var m map[string][]struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(out, &m); err != nil {
			return nil, err
		}
		var ids []string
		for _, it := range m[field] {
			if strings.HasPrefix(it.Name, *prefix) {
				ids = append(ids, it.ID)
			}
		}
		return ids, nil
	}
	var err error
	if l.Machines, err = list("machine", "machines"); err != nil {
		return err
	}
	if l.Points, err = list("point", "points"); err != nil {
		return err
	}
	if l.Disks, err = list("disk", "disks"); err != nil {
		return err
	}
	if l.Networks, err = list("network", "networks"); err != nil {
		return err
	}
	fmt.Printf("removing %d machines, %d points, %d disks, %d networks\n", len(l.Machines), len(l.Points), len(l.Disks), len(l.Networks))
	cctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	return l.Cleanup(cctx)
}
