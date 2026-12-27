package lab

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"testing"

	"github.com/gliderlabs/ssh"
	"github.com/pkg/sftp"
	gossh "golang.org/x/crypto/ssh"
)

func (s *Endpoint) ServeSSH(t *testing.T) {
	t.Helper()
	s.ServeForwarding(t, "yes")
}

// ServeForwarding rejects the opposite direction even when both peers
// share one network namespace. Unix defaults to the system OpenSSH server.
func (s *Endpoint) ServeForwarding(t *testing.T, direction string) {
	t.Helper()
	if runtime.GOOS != "windows" && os.Getenv("INTUN_E2E_SSH") != "embedded" {
		s.serveOpenSSH(t, direction)
		return
	}
	data, err := os.ReadFile(s.file("authorized"))
	if err != nil {
		t.Fatal(err)
	}
	authorized, _, _, _, err := gossh.ParseAuthorizedKey(data)
	if err != nil {
		t.Fatal(err)
	}
	s.serve(t, func(conn *net.TCPConn) {
		// Each connection owns its reverse listeners. No user account,
		// service installation or shell access is involved.
		reverse := new(ssh.ForwardedTCPHandler)
		server := &ssh.Server{
			HostSigners: []ssh.Signer{s.host},
			PublicKeyHandler: func(ctx ssh.Context, key ssh.PublicKey) bool {
				return ctx.User() == s.User && ssh.KeysEqual(key, authorized)
			},
			LocalPortForwardingCallback: func(_ ssh.Context, host string, _ uint32) bool {
				return direction != "remote" && (host == "127.0.0.1" || host == "::1" || host == "localhost")
			},
			ReversePortForwardingCallback: func(_ ssh.Context, host string, _ uint32) bool {
				return direction != "local" && host == "127.0.0.1"
			},
			RequestHandlers: map[string]ssh.RequestHandler{
				"tcpip-forward":        reverse.HandleSSHRequest,
				"cancel-tcpip-forward": reverse.HandleSSHRequest,
			},
			ChannelHandlers: map[string]ssh.ChannelHandler{
				"direct-tcpip": s.directTCPIP,
				"session":      ssh.DefaultSessionHandler,
			},
			SessionRequestCallback: func(_ ssh.Session, request string) bool {
				return request == "subsystem"
			},
			SubsystemHandlers: map[string]ssh.SubsystemHandler{"sftp": s.serveFiles},
		}
		server.HandleConn(conn)
	})
}

// SOCKS5 replies carry only a status byte. Keep the peer's original dial
// error for failed tests without changing the SSH handler or its decisions.
type forwardingChannel struct {
	gossh.NewChannel
	endpoint *Endpoint
}

func (ch forwardingChannel) Reject(reason gossh.RejectionReason, message string) error {
	ch.endpoint.recordDiagnostic(fmt.Sprintf("direct-tcpip rejected (%s): %s", reason, message))
	return ch.NewChannel.Reject(reason, message)
}

func (s *Endpoint) directTCPIP(server *ssh.Server, conn *gossh.ServerConn, ch gossh.NewChannel, ctx ssh.Context) {
	ssh.DirectTCPIPHandler(server, conn, forwardingChannel{ch, s}, ctx)
}

func (s *Endpoint) serveFiles(session ssh.Session) {
	server, err := sftp.NewServer(session, sftp.WithServerWorkingDirectory(s.Remote))
	if err != nil {
		_ = session.Exit(1)
		return
	}
	defer server.Close()
	_ = server.Serve()
}
