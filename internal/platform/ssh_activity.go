package platform

import (
	"context"
	"net"
	"sync/atomic"
	"time"
)

const (
	sshKeepaliveInterval = 30 * time.Second
	sshReplyGrace        = time.Second
	sshEarlyProbeSpacing = 15 * time.Second
)

// Observe the destination SSH stream, not individual channels: a silent UDP
// target is valid, and a response from a jump host proves nothing downstream.
type sshActivity struct {
	started time.Time
	checkAt atomic.Int64 // monotonic offset from started; zero when a read followed the write
	wake    chan struct{}
}

func newSSHActivity() *sshActivity {
	return &sshActivity{started: time.Now(), wake: make(chan struct{}, 1)}
}

type observedSSHConn struct {
	net.Conn
	activity *sshActivity
}

func (c *observedSSHConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if n > 0 && c.activity.checkAt.Load() != 0 {
		c.activity.checkAt.Store(0)
	}
	return n, err
}

func (c *observedSSHConn) Write(b []byte) (int, error) {
	if len(b) > 0 {
		c.activity.noteWrite()
	}
	return c.Conn.Write(b)
}

func (a *sshActivity) noteWrite() {
	// Signal before a potentially blocked write. Later writes must not move
	// the deadline indefinitely when the path is silently dropping traffic.
	if a.checkAt.Load() != 0 {
		return
	}
	deadline := time.Since(a.started) + sshReplyGrace
	if !a.checkAt.CompareAndSwap(0, int64(deadline)) {
		return
	}
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

// One worker owns both timers and all probes. The first probe seeds RTT;
// steady one-way traffic cannot turn every datagram into a keepalive.
func (a *sshActivity) watch(ctx context.Context, probe func() error) error {
	regular := time.NewTimer(0)
	defer regular.Stop()
	early := time.NewTimer(sshReplyGrace)
	early.Stop()
	defer early.Stop()
	wake := a.wake
	var nextEarly time.Time
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-wake:
			wake = nil
			early.Reset(max(sshReplyGrace, time.Until(nextEarly)))
			continue
		case <-early.C:
			at := a.checkAt.Load()
			if at == 0 {
				wake = a.wake
				continue
			}
			if wait := time.Duration(at) - time.Since(a.started); wait > 0 {
				early.Reset(wait)
				continue
			}
			nextEarly = time.Now().Add(sshEarlyProbeSpacing)
		case <-regular.C:
			early.Stop()
		}
		if err := probe(); err != nil {
			return err
		}
		regular.Reset(sshKeepaliveInterval)
		wake = a.wake
	}
}
