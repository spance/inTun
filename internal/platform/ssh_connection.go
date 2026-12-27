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

// SSHConnection owns the complete transport chain for a single run. The mutex
// protects client, observer and forward ownership, not network operations.
type SSHConnection struct {
	ctx           context.Context
	cancel        context.CancelFunc
	jumps         []*ssh.Client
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
	keepaliveMu   sync.Mutex
}

var sshLog = logging.Default().With("component", "ssh")

func newSSHConnection(parent context.Context) *SSHConnection {
	ctx, cancel := context.WithCancel(parent)
	return &SSHConnection{ctx: ctx, cancel: cancel}
}

func (c *SSHConnection) attachClient(client *ssh.Client, jump bool) bool {
	c.mu.Lock()
	if c.exited {
		c.mu.Unlock()
		_ = client.Close()
		return false
	}
	if jump {
		c.jumps = append(c.jumps, client)
	} else {
		c.client = client
	}
	c.mu.Unlock()
	return true
}

func (c *SSHConnection) activeClient() *ssh.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.exited {
		return nil
	}
	return c.client
}

// Stop detaches resources once and closes transports before remote listeners.
func (c *SSHConnection) Stop() error {
	var err error
	c.stopOnce.Do(func() {
		c.mu.Lock()
		jumps, client, forwards := c.jumps, c.client, c.forwards
		c.jumps, c.client, c.forwards = nil, nil, nil
		c.exited = true
		c.observe = nil
		c.mu.Unlock()

		if c.cancel != nil {
			c.cancel()
		}
		// Close the physical transport first. A remote listener's Close
		// otherwise waits for a cancel-tcpip-forward reply from a lost peer.
		for _, jump := range jumps {
			_ = jump.Close()
		}
		if client != nil {
			err = client.Close()
		}
		closeAll(forwards)
	})
	return err
}

// GetStats reads payload byte totals, excluding SSH and UDP framing overhead.
func (c *SSHConnection) GetStats() (int64, int64) {
	return c.totalUpload.Load(), c.totalDownload.Load()
}

// Observe installs a single subscriber and replays existing state outside the lock.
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
