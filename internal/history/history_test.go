package history

import (
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestRecorderKeepsEveryOpFromManyProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	r, err := Create(path)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for p := 0; p < 8; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			for i := 0; i < 250; i++ {
				c := r.Now()
				r.Add(Op{Process: p, Kind: "put", Key: "k", Value: "v", Outcome: OK, Call: c, Return: r.Now()})
			}
		}(p)
	}
	wg.Wait()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	ops, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 2000 {
		t.Fatalf("%d ops", len(ops))
	}
	per := map[int]int{}
	for _, o := range ops {
		per[o.Process]++
		if o.Return < o.Call {
			t.Fatalf("returned before it was called: %+v", o)
		}
	}
	for p := 0; p < 8; p++ {
		if per[p] != 250 {
			t.Fatalf("process %d: %d ops", p, per[p])
		}
	}
}

func TestReadSkipsBlankLinesAndRejectsBadOnes(t *testing.T) {
	ops, err := Read(strings.NewReader("{\"p\":1,\"f\":\"get\",\"o\":\"ok\"}\n\n{\"p\":2,\"f\":\"put\",\"o\":\"unknown\"}\n"))
	if err != nil || len(ops) != 2 || ops[1].Outcome != Unknown {
		t.Fatal(ops, err)
	}
	if _, err := Read(strings.NewReader("{\"p\":1\n")); err == nil {
		t.Fatal("a cut-off line was read")
	}
}
