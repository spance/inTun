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

// Link pauses one direction of the encrypted stream after some data passes.
// It does not interpret SSH packets or rely on the test machine's throughput.
type Link struct {
	*Endpoint
	armed          atomic.Bool
	paused, resume chan struct{}
	once           sync.Once
}

func (s *Endpoint) Intercept(t *testing.T, download bool) *Link {
	t.Helper()
	p := &Link{Endpoint: listen(t, s.Workspace), paused: make(chan struct{}), resume: make(chan struct{})}
	p.host = s.host
	p.Config(t, p.Profile("lab"))
	p.Trust(t)
	ctx := t.Context()
	p.serve(t, func(client *net.TCPConn) {
		server, err := net.DialTimeout("tcp4", s.Address(), 3*time.Second)
		if err != nil {
			return
		}
		defer server.Close()
		src, dst := net.Conn(server), net.Conn(client)
		if !download {
			src, dst = dst, src
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, _ = io.Copy(src, dst)
			_ = server.Close()
		}()
		p.forward(ctx, dst, src)
		_ = server.Close()
		_ = client.Close()
		<-done
	})
	return p
}

func (p *Link) forward(ctx context.Context, dst io.Writer, src io.Reader) {
	buf := make([]byte, 32768)
	var total int
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if p.armed.Load() {
				total += n
				if total >= 65536 && p.armed.CompareAndSwap(true, false) {
					close(p.paused)
					select {
					case <-p.resume:
					case <-ctx.Done():
						return
					}
				}
			}
			if _, err := dst.Write(buf[:n]); err != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func (p *Link) Arm()    { p.armed.Store(true) }
func (p *Link) Resume() { p.once.Do(func() { close(p.resume) }) }
func (p *Link) Wait(t *testing.T) {
	t.Helper()
	select {
	case <-p.paused:
	case <-time.After(5 * time.Second):
		t.Fatal("no transfer passed through the fault link")
	}
}
