package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

func newTestRelay() *relay {
	return &relay{stats: map[*connStat]struct{}{}, links: map[string]*link{}, wiresOnLoopback: true}
}

// A stream through two relays carries on, byte for byte, when every wire is
// dropped in the middle, as when the machines become a copy.
func TestLinkCarriesOn(t *testing.T) {
	// The program on the far machine: reads everything, echoes a hash.
	sink, _ := net.Listen("tcp", "127.0.0.1:0")
	got := make(chan []byte, 1)
	go func() {
		c, _ := sink.Accept()
		h := sha256.New()
		buf := make([]byte, 4096)
		var total int
		for total < 8<<20 {
			k, err := c.Read(buf)
			h.Write(buf[:k])
			time.Sleep(200 * time.Microsecond) // a slow reader, so drops land mid-stream
			total += k
			if err != nil {
				break
			}
		}
		c.Write([]byte("ok"))
		got <- h.Sum(nil)
	}()
	far := newTestRelay()
	in, _ := net.Listen("tcp", "127.0.0.1:0")
	go far.serveIn(in, sink.Addr().String())
	near := newTestRelay()
	local, _ := net.Listen("tcp", "127.0.0.1:0")
	go near.serve(local, in.Addr().String())

	app, err := net.Dial("tcp", local.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 8<<20)
	rand.Read(data)
	want := sha256.Sum256(data)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < len(data); i += 64 << 10 {
			if _, err := app.Write(data[i : i+64<<10]); err != nil {
				t.Errorf("write: %v", err)
				return
			}
		}
	}()
	// Drop every wire three times while bytes are moving.
	for i := 0; i < 3; i++ {
		time.Sleep(30 * time.Millisecond)
		near.carryOn()
		far.carryOn()
	}
	wg.Wait()
	select {
	case h := <-got:
		if !bytes.Equal(h, want[:]) {
			t.Fatal("the far program got other bytes than were sent")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("stream did not finish")
	}
	reply := make([]byte, 2)
	app.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadFull(app, reply); err != nil || string(reply) != "ok" {
		t.Fatalf("answer back: %q %v", reply, err)
	}
	if near.resumed.Load() == 0 || far.resumed.Load() == 0 {
		t.Fatalf("no link carried on: near %d far %d", near.resumed.Load(), far.resumed.Load())
	}
	if near.lost.Load()+far.lost.Load() != 0 {
		t.Fatalf("links lost: %d", near.lost.Load()+far.lost.Load())
	}
	t.Logf("carried on %d+%d times, %d+%d bytes sent again", near.resumed.Load(), far.resumed.Load(), near.resent.Load(), far.resent.Load())
}

// A stream the other end no longer knows (it began again) is closed.
func TestLinkUnknownCloses(t *testing.T) {
	sink, _ := net.Listen("tcp", "127.0.0.1:0")
	go func() {
		for {
			c, err := sink.Accept()
			if err != nil {
				return
			}
			go io.Copy(io.Discard, c)
		}
	}()
	far := newTestRelay()
	in, _ := net.Listen("tcp", "127.0.0.1:0")
	go far.serveIn(in, sink.Addr().String())
	near := newTestRelay()
	local, _ := net.Listen("tcp", "127.0.0.1:0")
	go near.serve(local, in.Addr().String())
	app, _ := net.Dial("tcp", local.Addr().String())
	app.Write([]byte("hello"))
	time.Sleep(100 * time.Millisecond)
	// The far relay starts again with nothing.
	far.mu.Lock()
	far.links = map[string]*link{}
	far.mu.Unlock()
	near.carryOn()
	app.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := app.Read(make([]byte, 1)); err == nil {
		t.Fatal("expected the connection to close")
	}
}
