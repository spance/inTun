package platform

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/spance/intun/internal/session"
)

const forwardDialTimeout = 10 * time.Second

type tcpForwarder struct{}

func (tcpForwarder) Start(conn *SSHConnection, spec session.ForwardSpec) error {
	var listener net.Listener
	var handle func(net.Conn)
	var err error
	switch spec.Type {
	case session.Local, session.Dynamic:
		var lc net.ListenConfig
		listener, err = lc.Listen(conn.ctx, "tcp", session.ForwardAddress(spec.LocalAddr))
		if err != nil {
			return session.NewFailure(session.FailureLocalListen, "local listen", err)
		}
		if spec.Type == session.Dynamic {
			handle = conn.handleDynamicForward
		} else {
			target := session.ForwardAddress(spec.RemoteAddr)
			handle = func(local net.Conn) { conn.handleLocalForward(local, target) }
		}
	case session.Remote:
		client := conn.activeClient()
		if client == nil {
			return session.NewFailure(session.FailureSSHConnectionLost, "remote listen", errors.New("connection unavailable"))
		}
		listener, err = client.Listen("tcp", session.ForwardAddress(spec.RemoteAddr))
		if err != nil {
			return session.NewFailure(session.FailureRemoteListen, "remote listen", err)
		}
		target := session.ForwardAddress(spec.LocalAddr)
		handle = func(remote net.Conn) { conn.handleRemoteForward(remote, target) }
	default:
		return fmt.Errorf("unknown TCP forward type: %d", spec.Type)
	}
	if !conn.addForward(listener) {
		return session.NewFailure(session.FailureCancelled, "start forward", context.Canceled)
	}
	sshLog.Info("TCP forward listening", "mode", spec.Type.String(), "listen", listener.Addr().String())
	go conn.acceptTCP(listener, handle)
	return nil
}

func (c *SSHConnection) acceptTCP(listener net.Listener, handle func(net.Conn)) {
	for {
		peer, err := listener.Accept()
		if err != nil {
			c.fail(session.NewFailure(session.FailureSSHConnectionLost, "accept", err))
			return
		}
		go handle(peer)
	}
}

// SSH owns its channels, but the local socket can still be waiting for a
// SOCKS greeting, dial or half-closed peer after the SSH transport is gone.
func (c *SSHConnection) ownLocal(socket net.Conn) func() {
	stop := context.AfterFunc(c.ctx, func() { _ = socket.Close() })
	return func() {
		if stop() {
			_ = socket.Close()
		}
	}
}

func (c *SSHConnection) dialTarget(target string) (net.Conn, error) {
	client := c.activeClient()
	if client == nil {
		return nil, net.ErrClosed
	}
	ctx, cancel := context.WithTimeout(c.ctx, forwardDialTimeout)
	defer cancel()
	return client.DialContext(ctx, "tcp", target)
}

func (c *SSHConnection) handleLocalForward(local net.Conn, target string) {
	defer c.ownLocal(local)()
	remote, err := c.dialTarget(target)
	if err != nil {
		sshLog.Debug("local forward target dial failed", "target", target, "error", err)
		return
	}
	c.bridgeTCP(local, remote)
}

func (c *SSHConnection) handleRemoteForward(remote net.Conn, target string) {
	dialer := net.Dialer{Timeout: forwardDialTimeout}
	local, err := dialer.DialContext(c.ctx, "tcp", target)
	if err != nil {
		_ = remote.Close()
		sshLog.Debug("remote forward target dial failed", "target", target, "error", err)
		return
	}
	defer c.ownLocal(local)()
	c.bridgeTCP(local, remote)
}

func (c *SSHConnection) handleDynamicForward(local net.Conn) {
	defer c.ownLocal(local)()
	target, err := negotiateSOCKS5(local)
	if err != nil {
		return
	}
	remote, err := c.dialTarget(target)
	if err != nil {
		reply := byte(socksNetworkFail)
		if errors.Is(err, net.ErrClosed) {
			reply = socksHostFail
		}
		_ = writeSOCKSReply(local, reply)
		return
	}
	if err := writeSOCKSReply(local, socksSuccess); err != nil {
		_ = remote.Close()
		return
	}
	c.bridgeTCP(local, remote)
}

func (c *SSHConnection) bridgeTCP(local, remote net.Conn) {
	proxyTCP(local, NewCountedConn(remote, &c.totalUpload, &c.totalDownload))
}
