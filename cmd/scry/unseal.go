package main

import (
	"flag"

	"github.com/UEddy/scry/internal/workload"
)

// unsealCmd runs inside a member of a store sealed with key shares, and
// unseals it whenever it starts sealed, as a store with its own seal does.
func unsealCmd(args []string) error {
	fs := flag.NewFlagSet("unseal", flag.ExitOnError)
	addr := fs.String("addr", "", "the member's own API address")
	key := fs.String("key", "/unseal.key", "the file with the key share")
	fs.Parse(args)
	workload.UnsealLoop(*addr, *key)
	return nil
}
