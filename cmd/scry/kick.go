package main

import (
	"flag"
	"fmt"
	"net"
	"os/exec"
	"strings"

	"github.com/google/nftables"
	"github.com/google/nftables/expr"
	"golang.org/x/sys/unix"
)

// kickCmd runs inside a copied machine. Its open TCP connections still point
// at the original machines' addresses, which do not exist on the copy's
// network, so they would hang until the program's own timeouts fire. This
// adds a rule that answers any packet to those addresses with a TCP reset:
// the program sees each old connection fail at once and dials again by name,
// which now resolves to the copy's machines.
func kickCmd(args []string) error {
	fs := flag.NewFlagSet("kick", flag.ExitOnError)
	from := fs.String("old", "", "the original machines' addresses, comma separated")
	self := fs.String("self-old", "", "this machine's own address in the original")
	fs.Parse(args)
	// A reset is sent back to the connection's own address, which in the
	// copy is this machine's old address. Keep that address on the loopback
	// so the reset is delivered here and the old connection is closed.
	if *self != "" {
		if out, err := exec.Command("ip", "addr", "add", *self+"/32", "dev", "lo").CombinedOutput(); err != nil && !strings.Contains(string(out), "exists") {
			return fmt.Errorf("ip addr add %s: %v: %s", *self, err, out)
		}
	}
	var addrs []net.IP
	for _, a := range strings.Split(*from, ",") {
		if a == "" {
			continue
		}
		ip := net.ParseIP(a).To4()
		if ip == nil {
			return fmt.Errorf("not an IPv4 address: %q", a)
		}
		addrs = append(addrs, ip)
	}
	c := &nftables.Conn{}
	table := c.AddTable(&nftables.Table{Family: nftables.TableFamilyIPv4, Name: "scry"})
	chain := c.AddChain(&nftables.Chain{
		Name: "old", Table: table, Type: nftables.ChainTypeFilter,
		Hooknum: nftables.ChainHookOutput, Priority: nftables.ChainPriorityFilter,
	})
	for _, ip := range addrs {
		c.AddRule(&nftables.Rule{Table: table, Chain: chain, Exprs: []expr.Any{
			&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseNetworkHeader, Offset: 16, Len: 4},
			&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: ip},
			&expr.Meta{Key: expr.MetaKeyL4PROTO, Register: 1},
			&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: []byte{unix.IPPROTO_TCP}},
			&expr.Reject{Type: unix.NFT_REJECT_TCP_RST},
		}})
		c.AddRule(&nftables.Rule{Table: table, Chain: chain, Exprs: []expr.Any{
			&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseNetworkHeader, Offset: 16, Len: 4},
			&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: ip},
			&expr.Verdict{Kind: expr.VerdictDrop},
		}})
	}
	if err := c.Flush(); err != nil {
		return fmt.Errorf("nftables: %w", err)
	}
	fmt.Printf("reset rule for %d old addresses\n", len(addrs))
	return nil
}
