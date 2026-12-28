// Runs inside a machine. Each worker owns a region of memory and writes a
// round number into every page in turn. Before it writes round r into a page
// it expects round r-1 there. A machine that carries on from a capture whose
// memory and processors are from different instants breaks that: a page is
// ahead (the memory was taken later), behind (earlier or put back), or other.
// Not part of scry.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const page = 4096

var bad, ahead, behind, other atomic.Int64
var rounds []atomic.Int64

func main() {
	mib, _ := strconv.Atoi(os.Args[1])
	workers, _ := strconv.Atoi(os.Args[2])
	runtime.GOMAXPROCS(workers + 1)
	rounds = make([]atomic.Int64, workers)
	dir := os.Getenv("TEAR_DIR")
	log, _ := os.OpenFile(dir+"/tear.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	for w := 0; w < workers; w++ {
		mem, err := syscall.Mmap(-1, 0, mib<<20, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE|syscall.MAP_POPULATE)
		if err != nil {
			fmt.Fprintln(log, "mmap:", err)
			os.Exit(1)
		}
		go work(w, mem, log)
	}
	for {
		time.Sleep(time.Second)
		s := fmt.Sprintf("%d bad=%d ahead=%d behind=%d other=%d rounds=", time.Now().UnixMilli(), bad.Load(), ahead.Load(), behind.Load(), other.Load())
		for w := range rounds {
			s += strconv.FormatInt(rounds[w].Load(), 10) + ","
		}
		os.WriteFile(dir+"/tear.status", []byte(s+"\n"), 0644)
	}
}

func work(w int, mem []byte, log *os.File) {
	runtime.LockOSThread()
	n := len(mem) / page
	logged := 0
	for r := uint64(1); ; r++ {
		for i := 0; i < n; i++ {
			p := (*uint64)(unsafe.Pointer(&mem[i*page]))
			v := *p
			if v != r-1 {
				bad.Add(1)
				kind := "other"
				switch v {
				case r:
					ahead.Add(1)
					kind = "ahead"
				case r - 2:
					behind.Add(1)
					kind = "behind"
				default:
					other.Add(1)
				}
				if logged < 20 {
					logged++
					fmt.Fprintf(log, "%d worker %d round %d page %d of %d: found %d (%s)\n", time.Now().UnixMilli(), w, r, i, n, v, kind)
				}
			}
			*p = r
		}
		rounds[w].Store(int64(r))
	}
}
