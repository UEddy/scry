// Command scry copies a running cluster into many copies, breaks each copy
// differently and checks which copies lose data.
package main

import (
	"fmt"
	"os"
)

const usage = `scry: copy a whole running cluster, break each copy, check for lost data

Usage:
  scry run     [flags]                            the whole thing: cut, settle check, fault sweep, replay, report, cleanup
  scry clean   [--prefix scry]                    remove everything an interrupted run left behind
  scry client  register|lockset|readset [flags]   run a workload (inside a client machine)
  scry probe   [flags]                            wait for a healthy cluster (inside a client machine)
  scry relay   [flags]                            pass peer traffic on, dropping it when the machine becomes a copy
  scry kick    --old ADDRS                        reset connections to the original's addresses (inside a copy)
  scry gate    [flags]                            cut a loaded cluster, start copies, check each copy settles
  scry sweep   [flags]                            cut, copy, break each copy its own way, check every copy
  scry check   [flags] HISTORY...                 check recorded histories
  scry local   [flags]                            run the workload and pauses against local processes
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "client":
		err = clientCmd(os.Args[2:])
	case "probe":
		err = probeCmd(os.Args[2:])
	case "relay":
		err = relayCmd(os.Args[2:])
	case "kick":
		err = kickCmd(os.Args[2:])
	case "gate":
		err = gateCmd(os.Args[2:])
	case "clean":
		err = cleanCmd(os.Args[2:])
	case "run":
		err = runCmd(os.Args[2:])
	case "sweep":
		err = sweepCmd(os.Args[2:])
	case "check":
		err = checkCmd(os.Args[2:])
	case "local":
		err = localCmd(os.Args[2:])
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "scry:", err)
		os.Exit(1)
	}
}
