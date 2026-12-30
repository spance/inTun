package platform

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/spance/intun/internal/session"
	"golang.org/x/crypto/ssh"
)

const networkTimeout = 10 * time.Second

// Waiting for the user has its own deadline. Keep transport cancellation active
// while suspending the network watchdog for each interactive exchange.
type handshakeWatch struct {
	timer *time.Timer
}

func (w *handshakeWatch) wrap(prompt session.Prompter) session.Prompter {
	if prompt == nil {
		return nil
	}
	return func(ctx context.Context, req session.AuthRequest) (session.AuthResponse, error) {
		if w.timer != nil && w.timer.Stop() {
			defer w.timer.Reset(networkTimeout)
		}
		return prompt(ctx, req)
	}
}

func (w *handshakeWatch) start(ctx context.Context, conn net.Conn, cancel context.CancelCauseFunc) func() error {
	stopClose := context.AfterFunc(ctx, func() { _ = conn.Close() })
	w.timer = time.AfterFunc(networkTimeout, func() { cancel(context.DeadlineExceeded) })
	return func() error {
		if !w.timer.Stop() {
			cancel(context.DeadlineExceeded)
		}
		stopClose()
		return context.Cause(ctx)
	}
}

func (e *SSHExecutor) dialSSHClient(authCtx *session.AuthContext, cfg *session.SSHConfig, knownHosts *KnownHosts, upstream *ssh.Client, activity *sshActivity) (*ssh.Client, error) {
	if cfg == nil || cfg.Host == "" {
		return nil, errors.New("no host specified")
	}
	port := cfg.Port
	if port == "" {
		port = "22"
	}
	var watch handshakeWatch
	ctx := authCtx.Context()
	handshakeCtx, finish := context.WithCancelCause(ctx)
	defer finish(nil)
	auth := authCtx.WithContext(handshakeCtx)
	auth.Prompt = watch.wrap(auth.Prompt)
	authMethods, authClosers, err := e.getAuthMethods(cfg, auth, auth.TunnelID)
	defer closeAll(authClosers)
	if err != nil {
		return nil, fmt.Errorf("authentication methods: %w", err)
	}
	if len(authMethods) == 0 {
		return nil, errors.New("authentication methods: none available")
	}

	sshConfig := &ssh.ClientConfig{
		User: cfg.User,
		Auth: authMethods,
		HostKeyCallback: func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			return knownHosts.VerifyHostKey(auth, auth.TunnelID, cfg.Host, port, key)
		},
	}
	addr := net.JoinHostPort(cfg.Host, port)
	dialCtx, cancel := context.WithTimeout(ctx, networkTimeout)

	var netConn net.Conn
	if upstream == nil {
		dialer := &net.Dialer{KeepAlive: 30 * time.Second}
		netConn, err = dialer.DialContext(dialCtx, "tcp", addr)
	} else {
		netConn, err = upstream.DialContext(dialCtx, "tcp", addr)
	}
	cancel()
	if err != nil {
		return nil, err
	}

	if activity != nil {
		netConn = &observedSSHConn{Conn: netConn, activity: activity}
	}
	stopWatch := watch.start(handshakeCtx, netConn, finish)
	sshConn, chans, reqs, err := ssh.NewClientConn(netConn, addr, sshConfig)
	if cause := stopWatch(); cause != nil {
		_ = netConn.Close()
		return nil, fmt.Errorf("SSH handshake: %w", cause)
	}
	if err != nil {
		_ = netConn.Close()
		return nil, err
	}
	return ssh.NewClient(sshConn, chans, reqs), nil
}
