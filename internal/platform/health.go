package platform

import (
	"fmt"
	"time"

	"github.com/spance/intun/internal/session"
)

const (
	sshKeepaliveInterval = 5 * time.Second
	sshKeepaliveTimeout  = 5 * time.Second
)

// Latency reads the last cached keepalive round trip without sending a probe.
func (c *SSHConnection) Latency() time.Duration {
	return time.Duration(c.latency.Load())
}

func (c *SSHConnection) sendKeepalive() {
	ticker := time.NewTicker(sshKeepaliveInterval)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			c.fail(session.NewFailure(session.FailureCancelled, "keepalive", c.ctx.Err()))
			return
		case <-ticker.C:
			if err := c.probe(); err != nil {
				c.fail(session.NewFailure(session.FailureSSHKeepalive, "keepalive", err))
				return
			}
		}
	}
}

func (c *SSHConnection) probe() error {
	latency, err := c.sendKeepaliveRequest()
	if err == nil {
		c.latency.Store(int64(latency))
	}
	return err
}

type globalRequester interface {
	SendRequest(name string, wantReply bool, payload []byte) (bool, []byte, error)
}

func (c *SSHConnection) sendKeepaliveRequest() (time.Duration, error) {
	c.keepaliveMu.Lock()
	defer c.keepaliveMu.Unlock()

	client := c.activeClient()
	if client == nil {
		return 0, fmt.Errorf("connection not available")
	}
	return sendGlobalRequestWithTimeout(client, client.Close, sshKeepaliveTimeout)
}

func sendGlobalRequestWithTimeout(requester globalRequester, closeRequest func() error, timeout time.Duration) (time.Duration, error) {
	if requester == nil {
		return 0, fmt.Errorf("requester is not available")
	}
	if timeout <= 0 {
		timeout = sshKeepaliveTimeout
	}
	start := time.Now()
	result := make(chan error, 1)
	go func() {
		_, _, err := requester.SendRequest("keepalive@openssh.org", true, nil)
		result <- err
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-result:
		if err != nil {
			return 0, err
		}
		// Zero denotes an unmeasured RTT. A successful reply can arrive
		// within the same clock tick and should still display as 0 ms.
		return max(time.Nanosecond, time.Since(start)), nil
	case <-timer.C:
		if closeRequest != nil {
			_ = closeRequest()
		}
		return 0, fmt.Errorf("request timed out after %s", timeout)
	}
}
