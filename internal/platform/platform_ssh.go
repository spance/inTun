package platform

import (
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/ssh"

	"github.com/spance/intun/internal/session"
)

// SSHExecutor creates a separate SSH client chain for each forward.
type SSHExecutor struct{}

// NewExecutor returns a transport that does not depend on an external ssh executable.
func NewExecutor() session.Executor {
	return &SSHExecutor{}
}

// Connect returns before dialing finishes. Observe the handle for failure or
// readiness.
func (e *SSHExecutor) Connect(authCtx *session.AuthContext, cfg *session.SSHConfig, spec session.ForwardSpec) (session.Connection, error) {
	conn := newSSHConnection(authCtx.Context())
	go e.connect(conn, authCtx.WithContext(conn.ctx), cfg, spec)

	return conn, nil
}

func (e *SSHExecutor) connect(conn *SSHConnection, auth *session.AuthContext, cfg *session.SSHConfig, spec session.ForwardSpec) {
	if err := conn.ctx.Err(); err != nil {
		conn.fail(session.NewFailure(session.FailureCancelled, "connect", err))
		return
	}
	if err := spec.Validate(); err != nil {
		conn.fail(session.NewFailure(session.FailureInvalidForward, "validate", err))
		return
	}

	if cfg == nil {
		conn.fail(session.NewFailure(session.FailureSSHConnection, "connect", errors.New("no SSH configuration provided")))
		return
	}
	if cfg.Host == "" {
		conn.fail(session.NewFailure(session.FailureSSHConnection, "connect", errors.New("no host specified")))
		return
	}

	knownHosts, err := NewKnownHosts()
	if err != nil {
		conn.fail(session.NewFailure(session.FailureKnownHosts, "load host keys", err))
		return
	}
	var upstream *ssh.Client
	for index := range cfg.ProxyJumps {
		jumpCfg := cfg.ProxyJumps[index]
		jump, dialErr := e.dialSSHClient(auth, &jumpCfg, knownHosts, upstream, nil)
		if dialErr != nil {
			conn.fail(session.WrapFailure(session.FailureSSHConnection, "proxy jump", fmt.Errorf("ProxyJump %s: %w", jumpCfg.Host, dialErr)))
			return
		}
		if !conn.attachClient(jump, true) {
			return
		}
		upstream = jump
	}

	activity := newSSHActivity()
	client, err := e.dialSSHClient(auth, cfg, knownHosts, upstream, activity)
	if err != nil {
		conn.fail(session.WrapFailure(session.FailureSSHConnection, "connect", fmt.Errorf("%s: %w", cfg.Host, err)))
		return
	}
	if !conn.attachClient(client, false) {
		return
	}

	go conn.sendKeepalive(activity)

	if err := e.startForward(conn, spec); err != nil {
		conn.fail(session.WrapFailure(session.FailureSSHConnection, "start forward", err))
		return
	}
	conn.setReady()

	go func() {
		err := client.Wait()
		if err == nil {
			err = errors.New("connection closed")
		}
		conn.fail(session.NewFailure(session.FailureSSHConnectionLost, "wait", err))
	}()
}

func closeAll(closers []io.Closer) {
	for _, closer := range closers {
		if closer != nil {
			_ = closer.Close()
		}
	}
}
