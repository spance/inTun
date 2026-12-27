package config

import (
	"slices"

	"github.com/spance/intun/internal/session"
)

// SSHConfig copies transport settings, including all identities on each jump.
func (h Host) SSHConfig() session.SSHConfig {
	cfg := session.SSHConfig{
		Host: h.Hostname, Port: h.Port, User: h.User,
		IdentityFile:   h.IdentityFile,
		IdentityFiles:  slices.Clone(h.IdentityFiles),
		IdentityAgent:  h.IdentityAgent,
		IdentitiesOnly: h.IdentitiesOnly,
	}
	for _, jump := range h.JumpHosts {
		cfg.ProxyJumps = append(cfg.ProxyJumps, jump.SSHConfig())
	}
	return cfg
}
