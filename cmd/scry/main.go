// Command scry copies a running cluster into many copies, breaks each copy
// differently and checks which copies lose data.
package main

import (
	"fmt"
	"os"
)

const usage = `scry: fork a running cluster at one exact moment, break every copy a different way, and find which fault broke it and when

Usage:
  scry run     [flags]                            the whole thing: cut, settle check, fault sweep, replay, report, cleanup
  scry clean   [--prefix scry]                    remove everything an interrupted run left behind
  scry client  register|lockset|readset [flags]   run a workload (inside a client machine)
  scry probe   [flags]                            wait for a healthy cluster (inside a client machine)
  scry relay   [flags]                            carry traffic between machines, counting every byte; connections carry on when the machine becomes a copy
  scry relayctl hold|release|count               hold the machine's relay still, let it go, or show its byte counts
  scry check   [flags] HISTORY...                 check recorded histories
  scry verify  [report.json ...]                  re-derive a run's headline numbers from its report and check its invariants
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
	case "relayctl":
		err = relayctlCmd(os.Args[2:])
	case "relay":
		err = relayCmd(os.Args[2:])
	case "unseal":
		err = unsealCmd(os.Args[2:])
	case "clean":
		err = cleanCmd(os.Args[2:])
	case "run":
		err = runCmd(os.Args[2:])
	case "check":
		err = checkCmd(os.Args[2:])
	case "verify":
		err = verifyCmd(os.Args[2:])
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
