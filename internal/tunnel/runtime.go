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
	t.failure = nil
	t.uploadBase = t.uploadBytes
	t.downloadBase = t.downloadBytes
	t.lastConnUpload = 0
	t.lastConnDownload = 0
	t.resetMetrics()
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
	defer t.mu.Unlock()
	if t.deleted || t.generation != generation || t.conn == nil || t.status == StatusError {
		return time.Time{}
	}
	var connectedAt time.Time
	if t.status == StatusConnecting && !state.ReadyAt.IsZero() {
		t.status = StatusRunning
		t.lastSample = state.ReadyAt
		connectedAt = state.ReadyAt
	}
	if state.Failure != nil {
		t.status = StatusError
		t.failure = state.Failure
		t.resetMetrics()
	}
	return connectedAt
}

func (t *Tunnel) stopRuntime(status Status, failure *session.Failure) detachedRuntime {
	t.mu.Lock()
	defer t.mu.Unlock()
	previous := t.detachRuntimeLocked()
	t.generation++
	t.status = status
	t.failure = failure
	t.resetMetrics()
	return previous
}

func (t *Tunnel) deleteRuntime() detachedRuntime {
	t.mu.Lock()
	defer t.mu.Unlock()
	previous := t.detachRuntimeLocked()
	t.generation++
	t.deleted = true
	t.status = StatusStopped
	t.failure = nil
	t.resetMetrics()
	return previous
}

func (t *Tunnel) detachRuntimeLocked() detachedRuntime {
	previous := detachedRuntime{
		cancel:       t.cancel,
		conn:         t.conn,
		lastUpload:   t.lastConnUpload,
		lastDownload: t.lastConnDownload,
	}
	t.cancel = nil
	t.conn = nil
	return previous
}

func (t *Tunnel) captureDetachedTotals(runtime detachedRuntime) {
	if runtime.conn == nil {
		return
	}
	up, down := runtime.conn.GetStats()
	deltaUp := max(0, up-runtime.lastUpload)
	deltaDown := max(0, down-runtime.lastDownload)

	t.mu.Lock()
	t.uploadBytes += deltaUp
	t.downloadBytes += deltaDown
	t.uploadBase += deltaUp
	t.downloadBase += deltaDown
	t.mu.Unlock()
}

func (t *Tunnel) setFailure(generation uint64, failure *session.Failure) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.deleted || generation != 0 && t.generation != generation {
		return false
	}
	t.status = StatusError
	t.failure = failure
	t.resetMetrics()
	return true
}
