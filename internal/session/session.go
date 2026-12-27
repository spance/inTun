package session

import (
	"slices"
	"time"
)

// SSHConfig is a resolved destination with ordered jump hosts and identities.
type SSHConfig struct {
	Host           string
	Port           string
	User           string
	IdentityFile   string
	IdentityFiles  []string
	IdentityAgent  string
	IdentitiesOnly bool
	ProxyJumps     []SSHConfig
}

// Clone detaches all slices, including identity lists on nested jumps.
func (cfg SSHConfig) Clone() SSHConfig {
	cfg.IdentityFiles = slices.Clone(cfg.IdentityFiles)
	cfg.ProxyJumps = slices.Clone(cfg.ProxyJumps)
	for i := range cfg.ProxyJumps {
		cfg.ProxyJumps[i] = cfg.ProxyJumps[i].Clone()
	}
	return cfg
}

// Endpoint is the display-safe part of a profile. Identities remain private to the runtime.
type Endpoint struct {
	Host, Port, User string
}

// Endpoint omits authentication options and the upstream route.
func (cfg SSHConfig) Endpoint() Endpoint {
	return Endpoint{Host: cfg.Host, Port: cfg.Port, User: cfg.User}
}

// State is replayed when the owner subscribes, including transitions during Connect.
type State struct {
	ReadyAt time.Time
	Failure *Failure
}

// Connection belongs to one tunnel generation. Its methods may be called
// concurrently by the monitor, transport and lifecycle controller.
type Connection interface {
	// Stop is idempotent. Counters remain readable for final accounting.
	Stop() error
	// Observe installs the owner callback and may replay state synchronously.
	// Invoke it outside transport locks: a failure may call Stop in return.
	// Callbacks already dispatched can arrive after a restart.
	Observe(func(State))
	// Both readings are local and must never issue a network request.
	GetStats() (uploadBytes, downloadBytes int64)
	Latency() time.Duration
}

// Executor starts transport work. A nil error transfers ownership of a
// non-nil handle to the caller, not proof that the listener is usable.
// Report readiness and subsequent failures through Connection.Observe.
type Executor interface {
	Connect(ctx *AuthContext, cfg *SSHConfig, spec ForwardSpec) (Connection, error)
}
