package tunnel

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
)

type Manager struct {
	tunnels  []*Tunnel
	nextID   int
	mu       sync.RWMutex
	executor session.Executor
	authCtx  *session.AuthContext
	history  *History
}

type Dependencies struct {
	Executor session.Executor
	Auth     *session.AuthContext
	History  *History
}

func NewManager(deps Dependencies) *Manager {
	return &Manager{
		nextID:   1,
		executor: deps.Executor,
		authCtx:  deps.Auth,
		history:  deps.History,
	}
}

// RecentForwards returns the last successful configuration of each mode, newest first.
func (m *Manager) RecentForwards(name string, cfg session.SSHConfig) []session.ForwardSpec {
	history := m.history
	if history == nil {
		return nil
	}
	return history.recent(name, cfg)
}

func (m *Manager) rememberReady(t *Tunnel, connectedAt time.Time) {
	if connectedAt.IsZero() || !t.hasSSHConfig {
		return
	}
	history := m.history
	if history != nil {
		history.remember(t.name, t.sshConfig, t.forward, connectedAt)
	}
}

func (m *Manager) Create(name string, cfg *session.SSHConfig, tunnelType session.TunnelType, localPort, remotePort string) (*Tunnel, error) {
	return m.CreateWithProtocol(name, cfg, tunnelType, session.TCP, localPort, remotePort)
}

func (m *Manager) CreateWithProtocol(name string, cfg *session.SSHConfig, tunnelType session.TunnelType, protocol session.NetworkProtocol, localPort, remotePort string) (*Tunnel, error) {
	m.mu.Lock()
	t := &Tunnel{
		id:        m.nextID,
		name:      name,
		forward:   session.ForwardSpec{Type: tunnelType, Protocol: protocol, LocalAddr: localPort, RemoteAddr: remotePort},
		status:    StatusConnecting,
		createdAt: time.Now(),
	}
	if cfg != nil {
		t.sshConfig = cfg.Clone()
		t.hasSSHConfig = true
	}
	m.nextID++
	m.tunnels = append(m.tunnels, t)
	m.mu.Unlock()

	if err := m.startTunnel(t); err != nil {
		return t, err
	}
	return t, nil
}

func (m *Manager) startTunnel(t *Tunnel) error {
	runCtx, cancel := context.WithCancel(m.authCtx.Context())
	auth := m.authCtx.WithContext(runCtx)
	auth.TunnelID = t.ID()

	generation, previous, err := t.beginStart(cancel)
	if err != nil {
		cancel()
		return err
	}
	t.stopDetachedRuntime(previous)

	var conn session.Connection
	if m.executor == nil {
		err = errors.New("no tunnel executor configured")
	} else {
		conn, err = m.executor.Connect(auth, t.SSHConfig(), t.ForwardSpec())
		if err == nil && conn == nil {
			err = errors.New("executor returned a nil connection")
		}
	}
	if err != nil {
		failure := session.WrapFailure(session.FailureSSHConnection, "connect", err)
		t.transition(generation, session.State{Failure: failure})
		return err
	}
	if !t.installConnection(generation, conn) {
		cancel()
		_ = conn.Stop()
		return context.Canceled
	}
	conn.Observe(func(state session.State) {
		m.rememberReady(t, t.transition(generation, state))
	})
	return nil
}

func (m *Manager) Stop(id int) error {
	t := m.find(id)
	if t == nil {
		return fmt.Errorf("tunnel %d not found", id)
	}
	t.stopRuntime(false)
	return nil
}

func (m *Manager) Restart(id int) error {
	t := m.find(id)
	if t == nil {
		return fmt.Errorf("tunnel %d not found", id)
	}
	return m.startTunnel(t)
}

func (m *Manager) Delete(id int) error {
	m.mu.Lock()
	var removed *Tunnel
	for i, t := range m.tunnels {
		if t.ID() == id {
			removed = t
			m.tunnels = slices.Delete(m.tunnels, i, i+1)
			break
		}
	}
	m.mu.Unlock()
	if removed == nil {
		return fmt.Errorf("tunnel %d not found", id)
	}
	removed.stopRuntime(true)
	return nil
}

func (m *Manager) members() []*Tunnel {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.tunnels)
}

func (m *Manager) StopAll() {
	for _, t := range m.members() {
		t.stopRuntime(false)
	}
}

func (m *Manager) find(id int) *Tunnel {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, t := range m.tunnels {
		if t.ID() == id {
			return t
		}
	}
	return nil
}

func (m *Manager) Get(id int) (Snapshot, bool) {
	t := m.find(id)
	if t == nil {
		return Snapshot{}, false
	}
	return t.Snapshot(), true
}

func (m *Manager) List() []Snapshot {
	tunnels := m.members()
	snapshots := make([]Snapshot, 0, len(tunnels))
	for _, t := range tunnels {
		snapshots = append(snapshots, t.Snapshot())
	}
	return snapshots
}

func (m *Manager) Sample(now time.Time) {
	for _, t := range m.members() {
		t.refreshStats(now)
	}
}

func (m *Manager) GetSFTPClient(id int) (sftp.RemoteFS, error) {
	t := m.find(id)
	if t == nil {
		return nil, fmt.Errorf("tunnel %d not found", id)
	}
	t.mu.RLock()
	status, conn, generation := t.status, t.conn, t.generation
	t.mu.RUnlock()
	if status != StatusRunning {
		return nil, fmt.Errorf("tunnel %d is not running", id)
	}
	sc, ok := conn.(sftp.Provider)
	if !ok {
		return nil, fmt.Errorf("tunnel %d does not support SFTP", id)
	}
	fs, err := sc.NewSFTPClient()
	if err != nil {
		return nil, err
	}
	// Opening the subsystem can outlive a stop or restart of the same ID.
	t.mu.RLock()
	current := t.status == StatusRunning && t.generation == generation
	t.mu.RUnlock()
	if !current {
		if fs != nil {
			_ = fs.Close()
		}
		return nil, fmt.Errorf("tunnel %d changed while opening SFTP: %w", id, context.Canceled)
	}
	return fs, nil
}
