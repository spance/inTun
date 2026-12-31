package tunnel

import (
	"context"
	"errors"
	"time"

	"github.com/spance/intun/internal/session"
)

var errTunnelDeleted = errors.New("tunnel has been deleted")

type detachedRuntime struct {
	cancel       context.CancelFunc
	conn         session.Connection
	lastUpload   int64
	lastDownload int64
}

func (t *Tunnel) beginStart(cancel context.CancelFunc) (uint64, detachedRuntime, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.deleted {
		return 0, detachedRuntime{}, errTunnelDeleted
	}
	previous := t.detachRuntimeLocked()
	t.generation++
	t.cancel = cancel
	t.status = StatusConnecting
	t.attemptAt = time.Now()
	t.failure = nil
	return t.generation, previous, nil
}

func (t *Tunnel) installConnection(generation uint64, conn session.Connection) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.deleted || t.generation != generation || t.status != StatusConnecting {
		return false
	}
	t.conn = conn
	return true
}

// A delayed callback can neither revive a stopped run nor replace its terminal error.
func (t *Tunnel) transition(generation uint64, state session.State) time.Time {
	t.mu.Lock()
	if t.deleted || t.generation != generation || (t.status != StatusRunning && t.status != StatusConnecting) {
		t.mu.Unlock()
		return time.Time{}
	}
	var connectedAt time.Time
	if t.status == StatusConnecting && t.conn != nil && !state.ReadyAt.IsZero() {
		t.status = StatusRunning
		t.lastSample = state.ReadyAt
		connectedAt = state.ReadyAt
	}
	if state.Failure == nil {
		t.mu.Unlock()
		return connectedAt
	}
	t.status = StatusError
	failure := *state.Failure
	t.failure = &failure
	previous := t.detachRuntimeLocked()
	t.mu.Unlock()
	t.stopDetachedRuntime(previous)
	return connectedAt
}

func (t *Tunnel) stopRuntime(permanent bool) {
	t.mu.Lock()
	previous := t.detachRuntimeLocked()
	t.generation++
	t.deleted = t.deleted || permanent
	t.status = StatusStopped
	t.failure = nil
	t.mu.Unlock()
	t.stopDetachedRuntime(previous)
}

func (t *Tunnel) detachRuntimeLocked() detachedRuntime {
	previous := detachedRuntime{
		cancel:       t.cancel,
		conn:         t.conn,
		lastUpload:   t.upload.last,
		lastDownload: t.download.last,
	}
	t.cancel = nil
	t.conn = nil
	t.resetMetrics()
	return previous
}

// Stop may invoke the observer, so transport calls must run outside t.mu.
func (t *Tunnel) stopDetachedRuntime(runtime detachedRuntime) {
	if runtime.cancel != nil {
		runtime.cancel()
	}
	if runtime.conn == nil {
		return
	}
	_ = runtime.conn.Stop()
	up, down := runtime.conn.GetStats()
	// Another run can already be sampling; never change its rate or baseline.
	t.mu.Lock()
	t.upload.total += byteDelta(up, runtime.lastUpload)
	t.download.total += byteDelta(down, runtime.lastDownload)
	t.mu.Unlock()
}
