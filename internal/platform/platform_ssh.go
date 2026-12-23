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
	runCtx, cancel := context.WithCancel(baseCtx)
	authCopy.Cancel = runCtx
	conn := &SSHConnection{
		authCtx: &authCopy,
		cancel:  cancel,
	}

	go e.connect(conn, cfg, spec)

	return conn, nil
}

func (e *SSHExecutor) connect(conn *SSHConnection, cfg *session.SSHConfig, spec session.ForwardSpec) {
	if conn.authCtx != nil && conn.authCtx.Cancel != nil {
		select {
		case <-conn.authCtx.Cancel.Done():
			conn.fail(session.NewFailure(session.FailureCancelled, "connect", context.Canceled))
			return
		default:
		}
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
	conn.knownHosts = knownHosts

	var (
		upstream *ssh.Client
		jumps    []*ssh.Client
	)
	for index := range cfg.ProxyJumps {
		jumpCfg := cfg.ProxyJumps[index]
		jump, dialErr := e.dialSSHClient(conn.authCtx.Cancel, conn.authCtx, &jumpCfg, knownHosts, upstream)
		if dialErr != nil {
			closeSSHClients(jumps)
			conn.fail(session.WrapFailure(session.FailureSSHConnection, "proxy jump", fmt.Errorf("ProxyJump %s: %w", jumpCfg.Host, dialErr)))
			return
		}
		jumps = append(jumps, jump)
		upstream = jump
	}

	client, err := e.dialSSHClient(conn.authCtx.Cancel, conn.authCtx, cfg, knownHosts, upstream)
	if err != nil {
		closeSSHClients(jumps)
		conn.fail(session.WrapFailure(session.FailureSSHConnection, "connect", fmt.Errorf("%s: %w", cfg.Host, err)))
		return
	}
	conn.mu.Lock()
	if conn.exited {
		conn.mu.Unlock()
		_ = client.Close()
		closeSSHClients(jumps)
		return
	}
	conn.client = client
	conn.keepaliveStop = make(chan struct{})
	for _, jump := range jumps {
		conn.forwards = append(conn.forwards, jump)
	}
	conn.mu.Unlock()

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

func closeSSHClients(clients []*ssh.Client) {
	for index := len(clients) - 1; index >= 0; index-- {
		_ = clients[index].Close()
	}
}

func closeAll(closers []io.Closer) {
	for _, closer := range closers {
		if closer != nil {
			_ = closer.Close()
		}
	}
}
