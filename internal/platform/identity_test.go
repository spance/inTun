package platform

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func testIdentity(t *testing.T) (string, ssh.PublicKey) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(key, "test")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "identity")
	if err := os.WriteFile(file, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}
	public, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return file, public
}

func TestSSHTriesNextIdentityAfterRejection(t *testing.T) {
	first, _ := testIdentity(t)
	second, accepted := testIdentity(t)
	hostKey := newIntegrationSigner(t)
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if bytes.Equal(key.Marshal(), accepted.Marshal()) {
				return nil, nil
			}
			return nil, errors.New("unexpected identity")
		},
	}
	config.AddHostKey(hostKey)
	server := startSSHServerWithConfig(t, t.TempDir(), config)
	cfg := server.config()
	cfg.IdentitiesOnly = true
	cfg.IdentityFiles = []string{first, second}
	methods, closers, err := (&SSHExecutor{}).getAuthMethods(cfg, nil, 1)
	defer closeAll(closers)
	if err != nil {
		t.Fatal(err)
	}
	client, err := ssh.Dial("tcp", server.listener.Addr().String(), &ssh.ClientConfig{
		User: cfg.User, Auth: methods, HostKeyCallback: ssh.FixedHostKey(hostKey.PublicKey()), Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	client.Close()
}
