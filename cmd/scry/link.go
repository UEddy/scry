package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"sync"
	"time"
)

// A link is one relayed connection between machines, seen from one end.
// The program on this machine talks to the relay over loopback (app); the
// relay carries its bytes to the other machine's relay over a wire. When a
// machine becomes a copy its address changes and every wire is lost, but
// the loopback connections are in the copy's memory and live on. Each end
// knows exactly how many bytes of the stream it has passed on and taken in:
// the counts that check the cut. So the dialing end dials the copy's
// machine again, both ends say how far they got, each sends again what the
// other has not had, and the stream carries on: no byte lost, none twice,
// and the programs never see the connection break.
//
// On the wire, bytes go in frames: data, an acknowledgment of how far this
// end has taken the stream in (so the other end can drop what it keeps for
// sending again), and the end of the stream.

const (
	frameData = 'D'
	frameAck  = 'A'
	frameFin  = 'F'

	// The most a link keeps sent but not acknowledged; the program waits
	// when it is reached. Bounds the relay's memory in a small machine.
	sendWindow = 1 << 20
	// How long a link without a wire waits for one before it gives up and
	// closes the program's connection.
	orphanFor = 8 * time.Second
	ackEvery  = 64 << 10
)

type hello struct {
	Key   string `json:"k"`
	Recv  int64  `json:"r"`
	Again bool   `json:"again,omitempty"` // to carry an existing stream on
}

type helloReply struct {
	Known bool  `json:"known"`
	Recv  int64 `json:"r"`
	Ended bool  `json:"ended,omitempty"` // the stream ended at this end, as the program closed it
}

type link struct {
	r       *relay
	st      *connStat
	app     net.Conn
	dialer  bool   // this end dials the wire
	target  string // where the dialer dials
	channel string // peer or client, by port

	recvMu   sync.Mutex // held while bytes from the wire go to the program
	mu       sync.Mutex
	cond     *sync.Cond
	wire     net.Conn
	gen      int
	buf      []byte // stream bytes from bufStart up to taken, kept to send again
	bufStart int64
	taken    int64 // how much of the stream the program has given this end
	writePos int64 // how far the current wire has been given the stream
	ackDue   bool
	lastAck  int64
	appEOF   bool
	finSent  bool
	done     bool
	broke    bool // ended because it could not carry on, not as a program closed it
	lostAt   time.Time
}

func newLink(r *relay, st *connStat, app net.Conn, dialer bool, target string) *link {
	l := &link{r: r, st: st, app: app, dialer: dialer, target: target}
	l.cond = sync.NewCond(&l.mu)
	st.l = l
	return l
}

// start runs the link on its first wire, already greeted.
func (l *link) start(wire net.Conn, rd *bufio.Reader) {
	l.r.addLink(l)
	l.attach(wire, rd, 0)
	go l.readApp()
}

// attach makes wire the link's wire, the other end having taken the stream
// in up to peerRecv.
func (l *link) attach(wire net.Conn, rd *bufio.Reader, peerRecv int64) bool {
	l.mu.Lock()
	if l.done {
		l.mu.Unlock()
		wire.Close()
		return false
	}
	if peerRecv < l.bufStart || peerRecv > l.taken {
		// What the other end needs is no longer kept: the stream cannot
		// carry on unbroken.
		l.mu.Unlock()
		log.Printf("link %s: other end has %d, kept %d..%d; closing", l.st.key, peerRecv, l.bufStart, l.taken)
		l.r.lost.Add(1)
		l.broke = true
		l.finish()
		wire.Close()
		return false
	}
	if l.gen > 0 {
		l.r.resumed.Add(1)
		l.r.resent.Add(max(l.st.sent.Load()-peerRecv, 0))
	}
	l.gen++
	gen := l.gen
	l.wire = wire
	l.writePos = peerRecv
	l.ackDue = true
	l.finSent = false
	l.lostAt = time.Time{}
	l.cond.Broadcast()
	l.mu.Unlock()
	go l.writeWire(wire, gen)
	go l.readWire(wire, rd, gen)
	return true
}

// readApp takes what the program sends and keeps it for the wire.
func (l *link) readApp() {
	buf := make([]byte, 32<<10)
	for {
		k, err := l.app.Read(buf)
		if k > 0 {
			l.mu.Lock()
			for !l.done && l.taken-l.bufStart+int64(k) > sendWindow && l.taken > l.bufStart {
				l.cond.Wait()
			}
			if l.done {
				l.mu.Unlock()
				return
			}
			l.buf = append(l.buf, buf[:k]...)
			l.taken += int64(k)
			l.cond.Broadcast()
			l.mu.Unlock()
		}
		if err != nil {
			l.mu.Lock()
			l.appEOF = true
			l.cond.Broadcast()
			l.mu.Unlock()
			return
		}
	}
}

// writeWire gives the wire what it has not had, acknowledgments, and the
// end of the stream, until the wire breaks or is replaced.
func (l *link) writeWire(wire net.Conn, gen int) {
	var hdr [9]byte
	for {
		l.mu.Lock()
		for !l.done && l.gen == gen && l.writePos == l.taken && !l.ackDue && !(l.appEOF && !l.finSent) {
			l.cond.Wait()
		}
		if l.done || l.gen != gen {
			l.mu.Unlock()
			return
		}
		var kind byte
		var val int64
		var chunk []byte
		end := l.writePos
		switch {
		case l.ackDue:
			kind, val = frameAck, l.st.recv.Load()
			l.ackDue, l.lastAck = false, val
		case l.writePos < l.taken:
			from := l.writePos - l.bufStart
			to := min(from+32<<10, int64(len(l.buf)))
			chunk = append([]byte(nil), l.buf[from:to]...)
			kind, val = frameData, int64(len(chunk))
			end += val
		default:
			kind = frameFin
			l.finSent = true
		}
		l.mu.Unlock()

		if d := l.r.delay.Load(); d > 0 && kind == frameData {
			time.Sleep(time.Duration(d))
		}
		for kind == frameData && l.r.holding(l) {
			time.Sleep(2 * time.Millisecond) // held back, not lost: it goes once let go
		}
		if l.r.sched != nil && kind == frameData {
			// Record this frame's place in the post-cut timeline, or, when
			// replaying, hold it for its turn (at most the cap; a copy that
			// has left the schedule is not held). Off in a normal run.
			if d, _ := l.r.sched.onFrame(l.st.key+"/"+l.st.dir, time.Now()); d > 0 {
				time.Sleep(d)
			}
		}
		hdr[0] = kind
		binary.BigEndian.PutUint64(hdr[1:], uint64(val))
		// The gate is shut while the relay holds: nothing moves, so the
		// counts are those of the cut.
		l.r.gate.RLock()
		_, err := wire.Write(hdr[:])
		if err == nil && chunk != nil {
			_, err = wire.Write(chunk)
		}
		if err == nil && end > l.st.sent.Load() {
			// sent is how far the stream has gone onto a wire: with the
			// relay holding it stands still, as the cut needs.
			l.st.sent.Store(end)
		}
		l.r.gate.RUnlock()
		if err != nil {
			l.wireLost(gen)
			return
		}
		if chunk != nil {
			l.mu.Lock()
			if l.gen == gen {
				l.writePos += int64(len(chunk))
			}
			l.mu.Unlock()
		}
		if kind == frameFin {
			l.finish()
			return
		}
	}
}

// readWire passes the other end's bytes to the program.
func (l *link) readWire(wire net.Conn, rd *bufio.Reader, gen int) {
	var hdr [9]byte
	buf := make([]byte, 32<<10)
	for {
		if _, err := io.ReadFull(rd, hdr[:]); err != nil {
			l.wireLost(gen)
			return
		}
		val := int64(binary.BigEndian.Uint64(hdr[1:]))
		switch hdr[0] {
		case frameAck:
			l.mu.Lock()
			if val > l.bufStart && val <= l.taken {
				l.buf = l.buf[val-l.bufStart:]
				if cap(l.buf) > 4*sendWindow && len(l.buf) < sendWindow {
					l.buf = append([]byte(nil), l.buf...)
				}
				l.bufStart = val
				l.cond.Broadcast()
			}
			l.mu.Unlock()
		case frameFin:
			l.finish()
			return
		case frameData:
			for val > 0 {
				k, err := rd.Read(buf[:min(val, int64(len(buf)))])
				if k > 0 {
					if d := l.r.delay.Load(); d > 0 {
						time.Sleep(time.Duration(d))
					}
					l.recvMu.Lock()
					l.mu.Lock()
					stale := l.gen != gen
					l.mu.Unlock()
					if stale {
						// A newer wire carries the stream on; what this
						// one still had comes again there.
						l.recvMu.Unlock()
						return
					}
					l.r.gate.RLock()
					w, werr := l.app.Write(buf[:k])
					l.st.recv.Add(int64(w))
					l.r.gate.RUnlock()
					l.recvMu.Unlock()
					val -= int64(k)
					if werr != nil {
						l.finish()
						return
					}
					l.mu.Lock()
					if l.st.recv.Load()-l.lastAck >= ackEvery {
						l.ackDue = true
						l.cond.Broadcast()
					}
					l.mu.Unlock()
				}
				if err != nil {
					l.wireLost(gen)
					return
				}
			}
			// Acknowledge soon even when little comes, so the other end
			// does not keep much.
			l.mu.Lock()
			if l.st.recv.Load() != l.lastAck {
				l.ackDue = true
				l.cond.Broadcast()
			}
			l.mu.Unlock()
		default:
			l.wireLost(gen)
			return
		}
	}
}

// wireLost is called when the wire of generation gen breaks. The program's
// connection is kept a while for a new wire: the dialing end dials again,
// the listening end waits to be dialed.
func (l *link) wireLost(gen int) {
	l.mu.Lock()
	if l.done || l.gen != gen {
		l.mu.Unlock()
		return
	}
	if l.wire != nil {
		l.wire.Close()
		l.wire = nil
	}
	l.gen++ // stop the old wire's goroutines
	lostGen := l.gen
	l.lostAt = time.Now()
	l.cond.Broadcast()
	l.mu.Unlock()
	if l.r.fault.Load() == faultIsolate || (l.r.fault.Load() == faultDeafen && !l.dialer) {
		l.finish()
		return
	}
	if l.dialer {
		go l.redial()
	} else {
		go func() {
			time.Sleep(orphanFor)
			l.mu.Lock()
			orphan := !l.done && l.wire == nil && l.gen == lostGen
			l.mu.Unlock()
			if orphan {
				l.r.lost.Add(1)
				l.mu.Lock()
				l.broke = true
				l.mu.Unlock()
				l.finish()
			}
		}()
	}
}

func (l *link) redial() {
	deadline := time.Now().Add(orphanFor)
	wait := 20 * time.Millisecond
	for time.Now().Before(deadline) {
		if l.r.fault.Load() == faultIsolate {
			break
		}
		wire, err := net.DialTimeout("tcp", l.target, 2*time.Second)
		if err == nil {
			rd, rep, err := greet(wire, hello{Key: l.st.key, Recv: l.recvNow(), Again: true})
			if err == nil {
				if !rep.Known {
					wire.Close()
					if rep.Ended {
						// The program at the other end closed it meanwhile.
						l.finish()
						return
					}
					// The other end no longer has this stream: it began
					// again, as after a crash.
					break
				}
				l.attach(wire, rd, rep.Recv)
				return
			}
			wire.Close()
		}
		time.Sleep(wait)
		wait = min(wait*2, 500*time.Millisecond)
	}
	l.r.lost.Add(1)
	l.mu.Lock()
	l.broke = true
	l.mu.Unlock()
	l.finish()
}

// finish ends the link: the program's connection closes, as a connection
// that ends does.
func (l *link) finish() {
	l.mu.Lock()
	if l.done {
		l.mu.Unlock()
		return
	}
	l.done = true
	broke := l.broke
	if l.wire != nil {
		l.wire.Close()
	}
	l.cond.Broadcast()
	l.mu.Unlock()
	l.app.Close()
	l.r.dropLink(l, broke)
}

// recvNow is how far the program has been given the stream, once no old
// wire can give it more.
func (l *link) recvNow() int64 {
	l.recvMu.Lock()
	defer l.recvMu.Unlock()
	return l.st.recv.Load()
}

// detach ends the current wire, as when a new one comes to take its place,
// and says how far the program has been given the stream.
func (l *link) detach() (int64, bool) {
	l.mu.Lock()
	if l.done {
		l.mu.Unlock()
		return 0, false
	}
	if l.wire != nil {
		l.wire.Close()
		l.wire = nil
	}
	l.gen++
	l.mu.Unlock()
	return l.recvNow(), true
}

// dropWire breaks the wire on purpose, keeping the program's connection:
// used when the machine becomes a copy.
func (l *link) dropWire() {
	l.mu.Lock()
	w := l.wire
	l.mu.Unlock()
	if w != nil {
		w.Close()
	}
}

// greet says hello on a new wire and reads the answer.
func greet(wire net.Conn, h hello) (*bufio.Reader, helloReply, error) {
	var rep helloReply
	wire.SetDeadline(time.Now().Add(3 * time.Second))
	defer wire.SetDeadline(time.Time{})
	b, _ := json.Marshal(h)
	if _, err := wire.Write(append(b, '\n')); err != nil {
		return nil, rep, err
	}
	rd := bufio.NewReaderSize(wire, 64<<10)
	line, err := rd.ReadBytes('\n')
	if err != nil {
		return nil, rep, err
	}
	if err := json.Unmarshal(line, &rep); err != nil {
		return nil, rep, err
	}
	return rd, rep, nil
}

// answer reads the hello on a wire that was dialed in.
func answer(wire net.Conn) (*bufio.Reader, hello, error) {
	var h hello
	wire.SetReadDeadline(time.Now().Add(3 * time.Second))
	defer wire.SetReadDeadline(time.Time{})
	rd := bufio.NewReaderSize(wire, 64<<10)
	line, err := rd.ReadBytes('\n')
	if err != nil {
		return nil, h, err
	}
	if err := json.Unmarshal(line, &h); err != nil {
		return nil, h, err
	}
	if h.Key == "" {
		return nil, h, errors.New("hello without a key")
	}
	return rd, h, nil
}

func reply(wire net.Conn, rep helloReply) error {
	b, _ := json.Marshal(rep)
	_, err := wire.Write(append(b, '\n'))
	return err
}
