package platform

import (
	"context"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/ssh"

	"github.com/spance/intun/internal/session"
)

type SSHExecutor struct{}

func NewExecutor() session.Executor {
	return &SSHExecutor{}
}

func (e *SSHExecutor) Connect(authCtx *session.AuthContext, cfg *session.SSHConfig, spec session.ForwardSpec) (session.Connection, error) {
	baseCtx := context.Background()
	authCopy := session.AuthContext{}
	if authCtx != nil {
		authCopy = *authCtx
		if authCtx.Cancel != nil {
			baseCtx = authCtx.Cancel
		}
	}
	conn := newSSHConnection(baseCtx)
	authCopy.Cancel = conn.ctx
	go e.connect(conn, &authCopy, cfg, spec)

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
		jump, dialErr := e.dialSSHClient(conn.ctx, auth, &jumpCfg, knownHosts, upstream)
		if dialErr != nil {
			conn.fail(session.WrapFailure(session.FailureSSHConnection, "proxy jump", fmt.Errorf("ProxyJump %s: %w", jumpCfg.Host, dialErr)))
			return
		}
		if !conn.attachClient(jump, true) {
			return
		}
		upstream = jump
	}

	client, err := e.dialSSHClient(conn.ctx, auth, cfg, knownHosts, upstream)
	if err != nil {
		conn.fail(session.WrapFailure(session.FailureSSHConnection, "connect", fmt.Errorf("%s: %w", cfg.Host, err)))
		return
	}
	if !conn.attachClient(client, false) {
		return
	}

	go conn.sendKeepalive()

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
