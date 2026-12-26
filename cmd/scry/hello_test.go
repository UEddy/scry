package main

import (
	"net"
	"testing"
)

func TestHelloRoundTrip(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	got := make(chan hello, 1)
	go func() {
		_, h, err := answer(b)
		if err != nil {
			t.Error(err)
			return
		}
		got <- h
		reply(b, helloReply{Known: true, Recv: 1234})
	}()
	_, rep, err := greet(a, hello{Key: "10.0.0.1:5>10.0.0.2:2382", Recv: 77, Again: true})
	if err != nil {
		t.Fatal(err)
	}
	h := <-got
	if h.Key != "10.0.0.1:5>10.0.0.2:2382" || h.Recv != 77 || !h.Again || !rep.Known || rep.Recv != 1234 {
		t.Fatalf("%+v %+v", h, rep)
	}
}

func TestHelloWithoutAKeyIsRefused(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go a.Write([]byte("{\"r\":5}\n"))
	if _, _, err := answer(b); err == nil {
		t.Fatal("answered a hello without a key")
	}
}
