package platform

import (
	"context"
	"fmt"
	"time"

	"github.com/spance/intun/internal/session"
)

const sshKeepaliveTimeout = 5 * time.Second

// Latency reads the last cached keepalive round trip without sending a probe.
func (c *SSHConnection) Latency() time.Duration {
	return time.Duration(c.latency.Load())
}

func (c *SSHConnection) sendKeepalive(activity *sshActivity) {
	err := activity.watch(c.ctx, c.probe)
	if c.ctx.Err() != nil {
		c.fail(session.NewFailure(session.FailureCancelled, "keepalive", c.ctx.Err()))
		return
	}
	// Publish the cause before Stop closes the transport. Otherwise Wait or
	// the UDP relay can report a secondary EOF instead of the probe timeout.
	c.fail(session.NewFailure(session.FailureSSHKeepalive, "keepalive", err))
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
	return sendGlobalRequestWithTimeout(c.ctx, client, sshKeepaliveTimeout)
}

func sendGlobalRequestWithTimeout(ctx context.Context, requester globalRequester, timeout time.Duration) (time.Duration, error) {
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
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-timer.C:
		return 0, fmt.Errorf("SSH keepalive timed out after %s", timeout)
	}
}
