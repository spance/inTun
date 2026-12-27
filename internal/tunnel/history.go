package tunnel

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/spance/intun/internal/session"
)

// History keeps the latest successful forwarding configuration for each SSH profile and mode.
type History struct {
	dir string

	mu      sync.RWMutex
	entries map[string]map[forwardMode]historyEntry
	pending map[string]historyEntry
	wake    chan struct{}
	done    chan struct{}
	closed  bool
}

type forwardMode struct {
	direction session.TunnelType
	protocol  session.NetworkProtocol
}

type historyEntry struct {
	Profile     string              `json:"profile"`
	Forward     session.ForwardSpec `json:"forward"`
	ConnectedAt time.Time           `json:"connected_at"`
	Order       uint64              `json:"order,omitempty"`
}

// OpenHistory loads saved configurations and starts a background writer. An empty
// directory path keeps history in memory for this process.
func OpenHistory(dir string) *History {
	h := &History{dir: dir, entries: make(map[string]map[forwardMode]historyEntry)}
	if dir != "" {
		h.load()
		h.pending = make(map[string]historyEntry)
		h.wake = make(chan struct{}, 1)
		h.done = make(chan struct{})
		go h.writeLoop()
	}
	return h
}

// Close waits for queued writes to finish.
func (h *History) Close() {
	h.mu.Lock()
	if !h.closed {
		h.closed = true
		if h.wake != nil {
			close(h.wake)
		}
	}
	h.mu.Unlock()
	if h.done != nil {
		<-h.done
	}
}

func (h *History) recent(name string, cfg session.SSHConfig) []session.ForwardSpec {
	profile := historyProfileKey(name, cfg)
	h.mu.RLock()
	modes := h.entries[profile]
	entries := make([]historyEntry, 0, len(modes))
	for _, entry := range modes {
		entries = append(entries, entry)
	}
	h.mu.RUnlock()

	slices.SortFunc(entries, func(a, b historyEntry) int {
		if byTime := b.ConnectedAt.Compare(a.ConnectedAt); byTime != 0 {
			return byTime
		}
		return cmp.Compare(b.Order, a.Order)
	})
	forwards := make([]session.ForwardSpec, 0, len(entries))
	for _, entry := range entries {
		forwards = append(forwards, entry.Forward)
	}
	return forwards
}

func (h *History) remember(name string, cfg session.SSHConfig, spec session.ForwardSpec, connectedAt time.Time) {
	profile := historyProfileKey(name, cfg)
	if profile == "" || spec.Validate() != nil {
		return
	}
	if spec.Type == session.Dynamic {
		spec.RemoteAddr = ""
	}
	entry := historyEntry{Profile: profile, Forward: spec, ConnectedAt: connectedAt}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	// Several readiness events can share one clock tick. Persist their
	// arrival order so reopening does not depend on map or file order.
	for _, other := range h.entries[profile] {
		if entry.ConnectedAt.Equal(other.ConnectedAt) {
			entry.Order = max(entry.Order, other.Order+1)
		}
	}
	if !h.setEntry(entry) || h.wake == nil {
		return
	}
	h.pending[entry.filename()] = entry
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

func (h *History) setEntry(entry historyEntry) bool {
	modes := h.entries[entry.Profile]
	if modes == nil {
		modes = make(map[forwardMode]historyEntry)
		h.entries[entry.Profile] = modes
	}
	mode := forwardMode{direction: entry.Forward.Type, protocol: entry.Forward.Protocol}
	if previous, ok := modes[mode]; ok && entry.ConnectedAt.Before(previous.ConnectedAt) {
		return false
	}
	modes[mode] = entry
	return true
}

type historyEndpoint struct {
	Host, Port, User string
}

func historyProfileKey(name string, cfg session.SSHConfig) string {
	if cfg.Host == "" {
		return ""
	}
	endpoint := func(config session.SSHConfig) historyEndpoint {
		port := config.Port
		if port == "" {
			port = "22"
		}
		return historyEndpoint{Host: config.Host, Port: port, User: config.User}
	}
	profile := struct {
		Name  string
		Route []historyEndpoint
	}{Name: name, Route: make([]historyEndpoint, 1, len(cfg.ProxyJumps)+1)}
	profile.Route[0] = endpoint(cfg)
	for _, jump := range cfg.ProxyJumps {
		profile.Route = append(profile.Route, endpoint(jump))
	}
	data, _ := json.Marshal(profile)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
