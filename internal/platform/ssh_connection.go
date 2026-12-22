package platform

import (
	"context"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spance/intun/internal/logging"
	"github.com/spance/intun/internal/session"
	"golang.org/x/crypto/ssh"
)

type SSHConnection struct {
	client        *ssh.Client
	state         session.State
	observe       func(session.State)
	exited        bool
	latency       atomic.Int64
	mu            sync.RWMutex
	stopOnce      sync.Once
	forwards      []io.Closer
	totalUpload   atomic.Int64
	totalDownload atomic.Int64
	knownHosts    *KnownHosts
	authCtx       *session.AuthContext
	cancel        context.CancelFunc
	keepaliveStop chan struct{}
	keepaliveMu   sync.Mutex
}

var sshLog = logging.Default().With("component", "ssh")

func (c *SSHConnection) Stop() error {
	var err error
	c.stopOnce.Do(func() {
		c.mu.Lock()
		keepaliveStop := c.keepaliveStop
		forwards := append([]io.Closer(nil), c.forwards...)
		client := c.client
		c.exited = true
		c.observe = nil
		c.mu.Unlock()

		if c.cancel != nil {
			c.cancel()
		}
		if keepaliveStop != nil {
			close(keepaliveStop)
		}
		for _, f := range forwards {
			_ = f.Close()
		}
		if client != nil {
			err = client.Close()
		}
	})
	return err
}

func (c *SSHConnection) GetStats() (int64, int64) {
	return c.totalUpload.Load(), c.totalDownload.Load()
}

func (c *SSHConnection) Observe(notify func(session.State)) {
	c.mu.Lock()
	if !c.exited {
		c.observe = notify
	}
	state := c.state
	c.mu.Unlock()
	if state.Failure != nil || !state.ReadyAt.IsZero() {
		notify(state)
	}
}

func (c *SSHConnection) setReady() {
	c.mu.Lock()
	if c.exited || !c.state.ReadyAt.IsZero() {
		c.mu.Unlock()
		return
	}
	c.state.ReadyAt = time.Now()
	state, notify := c.state, c.observe
	c.mu.Unlock()
	if notify != nil {
		notify(state)
	}
}

// The first terminal event owns the failure. Stop and late transport errors are silent.
func (c *SSHConnection) fail(failure *session.Failure) {
	c.mu.Lock()
	if c.exited {
		c.mu.Unlock()
		return
	}
	c.exited = true
	c.state.Failure = failure
	state, notify := c.state, c.observe
	c.mu.Unlock()

	if notify != nil {
		notify(state)
	}
	if failure.Code != session.FailureCancelled {
		sshLog.Warn("connection failed", "op", failure.Op, "code", failure.Code, "error", failure.Detail)
	}
	_ = c.Stop()
}

func (c *SSHConnection) addForward(f io.Closer) bool {
	c.mu.Lock()
	if c.exited {
		c.mu.Unlock()
		_ = f.Close()
		return false
	}
	c.forwards = append(c.forwards, f)
	c.mu.Unlock()
	return true
}
