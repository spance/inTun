package platform

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/spance/intun/internal/session"
)

// KnownHosts verifies keys against the current user's OpenSSH host file.
type KnownHosts struct {
	path string
}

// All tunnels in this process share the same file, but not a handshake.
// Never hold the file lock while waiting for an interactive decision.
var knownHostsFile sync.RWMutex

// NewKnownHosts resolves the file location without trusting its contents.
func NewKnownHosts() (*KnownHosts, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot get home dir: %w", err)
	}
	return &KnownHosts{path: filepath.Join(home, ".ssh", "known_hosts")}, nil
}

// VerifyHostKey prompts for unknown keys only, never for a changed key or invalid
// file.
func (k *KnownHosts) VerifyHostKey(ctx *session.AuthContext, id int, host string, port string, key ssh.PublicKey) error {
	if port == "" {
		port = "22"
	}
	address := net.JoinHostPort(host, port)
	knownHostsFile.RLock()
	known, err := k.check(address, key)
	knownHostsFile.RUnlock()
	if err != nil || known {
		return err
	}
	if ctx == nil || ctx.Prompt == nil {
		return session.NewFailure(session.FailureHostKeyUnknown, "verify host", errors.New("no auth context"))
	}
	resp, err := ctx.Request(session.AuthRequest{
		ID:          id,
		Type:        session.AuthRequestHostKey,
		Host:        address,
		Fingerprint: ssh.FingerprintSHA256(key),
	})
	if err != nil {
		return err
	}
	if !resp.Accept {
		return errors.New("host key rejected")
	}
	if err := ctx.Context().Err(); err != nil {
		return err
	}
	if err := k.Add(address, key); err != nil {
		return fmt.Errorf("failed to save host key: %w", err)
	}
	return nil
}

// check requires the file lock. Only a missing entry may lead to a prompt.
func (k *KnownHosts) check(address string, key ssh.PublicKey) (bool, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" || port == "" || strings.ContainsAny(address, " \t\r\n,*!?") {
		return false, errors.New("invalid hostname for known_hosts")
	}
	callback, err := knownhosts.New(k.path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, session.NewFailure(session.FailureKnownHosts, "load host keys", err)
	}
	// Pass the configured endpoint, not the address of a ProxyJump peer.
	err = callback(address, &net.TCPAddr{IP: net.IPv4zero, Port: 22}, key)
	if err == nil {
		return true, nil
	}
	var keyErr *knownhosts.KeyError
	if errors.As(err, &keyErr) && len(keyErr.Want) == 0 {
		return false, nil
	}
	return false, session.NewFailure(session.FailureHostKeyMismatch, "verify host", fmt.Errorf("%s key changed", host))
}

// Add rechecks under the process lock before appending an approved key.
func (k *KnownHosts) Add(hostname string, key ssh.PublicKey) error {
	knownHostsFile.Lock()
	defer knownHostsFile.Unlock()

	// A different tunnel may have saved a key while the prompt was open.
	if known, err := k.check(hostname, key); err != nil || known {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(k.path), 0700); err != nil {
		return err
	}
	return appendHostKey(k.path, knownhosts.Line([]string{hostname}, key))
}

func appendHostKey(path, line string) (err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if size := info.Size(); size > 0 {
		var last [1]byte
		if _, err := f.ReadAt(last[:], size-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			line = "\n" + line
		}
	}
	_, err = f.WriteString(line + "\n")
	return err
}
