// Package session defines the contracts shared by tunnel orchestration and transports.
package session

import (
	"slices"
	"time"
)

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

func (cfg SSHConfig) Endpoint() Endpoint {
	return Endpoint{Host: cfg.Host, Port: cfg.Port, User: cfg.User}
}

// State is replayed when the owner subscribes, including transitions during Connect.
type State struct {
	ReadyAt time.Time
	Failure *Failure
}

type Connection interface {
	Stop() error
	Observe(func(State))
	// Both readings are local and must never issue a network request.
	GetStats() (uploadBytes, downloadBytes int64)
	Latency() time.Duration
}

type Executor interface {
	Connect(ctx *AuthContext, cfg *SSHConfig, spec ForwardSpec) (Connection, error)
}
