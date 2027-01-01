package lab

import (
	"context"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Link controls the encrypted stream without interpreting SSH packets.
type Link struct {
	*Endpoint
	up, down atomic.Uint64
	pause    atomic.Pointer[pauseGate]
}

type pauseGate struct {
	remaining      atomic.Int64
	paused, resume chan struct{}
	release        sync.Once
}

// Only the read crossing the threshold pauses, even on concurrent streams.
func (g *pauseGate) reached(n int) bool {
	if g == nil {
		return false
	}
	for left := g.remaining.Load(); left > 0; left = g.remaining.Load() {
		if g.remaining.CompareAndSwap(left, left-int64(n)) {
			return left <= int64(n)
		}
	}
	return false
}

func (s *Endpoint) Intercept(t *testing.T, download bool) *Link {
	t.Helper()
	p := &Link{Endpoint: listen(t, s.Workspace)}
	p.host = s.host
	p.Config(t, p.Profile("lab"))
	p.Trust(t)
	ctx := t.Context()
	p.serve(t, func(client *net.TCPConn) {
		up, down := p.up.Load(), p.down.Load()
		server, err := net.DialTimeout("tcp4", s.Address(), 3*time.Second)
		if err != nil {
			return
		}
		defer server.Close()
		done := make(chan struct{})
		go func() {
			defer close(done)
			p.forward(ctx, server, client, &p.up, up, !download)
			_ = server.Close()
		}()
		p.forward(ctx, client, server, &p.down, down, download)
		_ = server.Close()
		_ = client.Close()
		<-done
	})
	return p
}

// Blackhole silently discards both directions of existing sessions. A fresh
// connection can use the same endpoint, as after a NAT mapping change.
func (p *Link) Blackhole() {
	p.LoseUpstream()
	p.LoseDownstream()
}

func (p *Link) LoseUpstream()   { p.up.Add(1) }
func (p *Link) LoseDownstream() { p.down.Add(1) }

func (p *Link) forward(ctx context.Context, dst io.Writer, src io.Reader, generation *atomic.Uint64, epoch uint64, canPause bool) {
	buf := make([]byte, 32768)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if g := p.pause.Load(); canPause && g.reached(n) {
				close(g.paused)
				select {
				case <-g.resume:
				case <-ctx.Done():
					return
				}
			}
			if generation.Load() == epoch {
				if _, err := dst.Write(buf[:n]); err != nil {
					return
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func (p *Link) Arm()       { p.arm(65536) }
func (p *Link) PauseNext() { p.arm(1) }
func (p *Link) arm(size int64) {
	g := &pauseGate{paused: make(chan struct{}), resume: make(chan struct{})}
	g.remaining.Store(size)
	p.pause.Store(g)
}
func (p *Link) Resume() {
	if g := p.pause.Load(); g != nil {
		g.release.Do(func() { close(g.resume) })
	}
}
func (p *Link) Wait(t *testing.T) {
	t.Helper()
	select {
	case <-p.pause.Load().paused:
	case <-time.After(5 * time.Second):
		t.Fatal("no transfer passed through the fault link")
	}
}
