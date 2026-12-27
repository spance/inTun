package lab

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"golang.org/x/crypto/ssh"
)

// Endpoint accepts only loopback connections. Hold and Drop control the
// transport independently of the client, including during SSH negotiation.
type Endpoint struct {
	*Workspace
	host, identity ssh.Signer
	listener       *net.TCPListener
	mu             sync.Mutex
	gate           chan struct{}
	clients        map[*net.TCPConn]bool
	diagnostic     string
	wg             sync.WaitGroup
}

func key(t *testing.T, path string, phrase []byte) ssh.Signer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var block *pem.Block
	if len(phrase) > 0 {
		block, err = ssh.MarshalPrivateKeyWithPassphrase(private, "fixture", phrase)
	} else {
		block, err = ssh.MarshalPrivateKey(private, "fixture")
	}
	if err != nil {
		t.Fatal(err)
	}
	Write(t, path, pem.EncodeToMemory(block))
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func listen(t *testing.T, w *Workspace) *Endpoint {
	t.Helper()
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	s := &Endpoint{Workspace: w, listener: l, clients: map[*net.TCPConn]bool{}}
	t.Cleanup(func() {
		_ = l.Close()
		s.Release()
		s.Drop()
		s.wg.Wait()
		if t.Failed() {
			if msg := s.lastDiagnostic(); msg != "" {
				t.Logf("last SSH server diagnostic: %.300s", msg)
			}
		}
	})
	return s
}

func (s *Endpoint) recordDiagnostic(msg string) {
	s.mu.Lock()
	s.diagnostic = msg
	s.mu.Unlock()
}

func (s *Endpoint) lastDiagnostic() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.diagnostic
}

func Prepare(t *testing.T, w *Workspace, phrase []byte) *Endpoint {
	t.Helper()
	s := listen(t, w)
	s.host = key(t, s.file("host"), nil)
	s.identity = key(t, s.file("identity"), phrase)
	Write(t, s.file("authorized"), ssh.MarshalAuthorizedKey(s.identity.PublicKey()))
	w.Config(t, s.Profile("lab"))
	s.Trust(t)
	return s
}

func (s *Endpoint) file(name string) string { return filepath.Join(s.SSH, name) }
func (s *Endpoint) Address() string         { return s.listener.Addr().String() }
func (s *Endpoint) hostConfig(alias string) string {
	return fmt.Sprintf("Host %s\n HostName 127.0.0.1\n User %s\n Port %d\n",
		alias, s.User, s.listener.Addr().(*net.TCPAddr).Port)
}

func (s *Endpoint) Profile(alias string) string {
	return s.hostConfig(alias) + " IdentitiesOnly yes\n IdentityFile ~/.ssh/identity\n"
}

func (s *Endpoint) AgentProfile(alias string) string {
	return s.hostConfig(alias) + " IdentitiesOnly no\n IdentityAgent SSH_AUTH_SOCK\n"
}

func (s *Endpoint) Fingerprint() string { return ssh.FingerprintSHA256(s.host.PublicKey()) }
func (s *Endpoint) Trust(t *testing.T) {
	_, port, _ := net.SplitHostPort(s.Address())
	line := "[127.0.0.1]:" + port + " " + string(ssh.MarshalAuthorizedKey(s.host.PublicKey()))
	f, err := os.OpenFile(s.file("known_hosts"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err = f.WriteString(line); err != nil {
		t.Fatal(err)
	}
}

func (s *Endpoint) Hold() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.gate == nil {
		s.gate = make(chan struct{})
	}
}
func (s *Endpoint) Release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.gate != nil {
		close(s.gate)
		s.gate = nil
	}
}

// Sessions returns accepted sockets, including gated handshakes. The entry
// stays live until the corresponding server process or handler has exited.
func (s *Endpoint) Sessions() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.clients)
}
func (s *Endpoint) Drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for conn := range s.clients {
		// sshd holds a duplicate descriptor. Closing the Go handle alone
		// would not disconnect an already authenticated child.
		_ = conn.CloseRead()
		_ = conn.CloseWrite()
	}
}
func (s *Endpoint) serve(t *testing.T, handle func(*net.TCPConn)) {
	ctx := t.Context()
	s.wg.Go(func() {
		for {
			conn, err := s.listener.AcceptTCP()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.clients[conn] = true
			gate := s.gate
			s.mu.Unlock()
			s.wg.Go(func() {
				defer func() {
					_ = conn.Close()
					s.mu.Lock()
					delete(s.clients, conn)
					s.mu.Unlock()
				}()
				if gate != nil {
					select {
					case <-gate:
					case <-ctx.Done():
						return
					}
				}
				if ctx.Err() == nil {
					handle(conn)
				}
			})
		}
	})
}
