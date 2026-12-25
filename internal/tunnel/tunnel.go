package tunnel

import (
	"context"
	"sync"
	"time"

	"github.com/spance/intun/internal/session"
)

type Status int

const (
	StatusStopped Status = iota
	StatusRunning
	StatusConnecting
	StatusError
)

func (s Status) String() string {
	switch s {
	case StatusStopped:
		return "Stopped"
	case StatusRunning:
		return "Running"
	case StatusConnecting:
		return "Connecting"
	case StatusError:
		return "Error"
	default:
		return "Unknown"
	}
}

type Snapshot struct {
	ID            int
	Name          string
	Endpoint      session.Endpoint
	Forward       session.ForwardSpec
	Status        Status
	Error         string
	Failure       *session.Failure
	CreatedAt     time.Time
	UploadBytes   int64
	DownloadBytes int64
	UploadSpeed   int64
	DownloadSpeed int64
	Latency       time.Duration
	LatencyKnown  bool
}

type Tunnel struct {
	id           int
	name         string
	sshConfig    session.SSHConfig
	hasSSHConfig bool
	forward      session.ForwardSpec
	status       Status
	conn         session.Connection
	failure      *session.Failure
	createdAt    time.Time
	upload       trafficMeter
	download     trafficMeter
	latency      time.Duration

	generation uint64
	cancel     context.CancelFunc
	lastSample time.Time
	deleted    bool
	mu         sync.RWMutex
}

func (t *Tunnel) ID() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.id
}

func (t *Tunnel) SSHConfig() *session.SSHConfig {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if !t.hasSSHConfig {
		return &session.SSHConfig{}
	}
	copy := t.sshConfig.Clone()
	return &copy
}

func (t *Tunnel) ForwardSpec() session.ForwardSpec {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.forward
}

func (t *Tunnel) Snapshot() Snapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()
	var failure *session.Failure
	if t.failure != nil {
		copy := *t.failure
		failure = &copy
	}
	return Snapshot{
		ID:            t.id,
		Name:          t.name,
		Endpoint:      t.sshConfig.Endpoint(),
		Forward:       t.forward,
		Status:        t.status,
		Error:         failure.Error(),
		Failure:       failure,
		CreatedAt:     t.createdAt,
		UploadBytes:   t.upload.total,
		DownloadBytes: t.download.total,
		UploadSpeed:   t.upload.rate,
		DownloadSpeed: t.download.rate,
		Latency:       t.latency,
		LatencyKnown:  t.latency > 0,
	}
}
