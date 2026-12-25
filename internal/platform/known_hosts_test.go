package platform

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spance/intun/internal/session"
	"golang.org/x/crypto/ssh/knownhosts"
)

func TestHostApprovalRechecksKeysSavedDuringPrompt(t *testing.T) {
	for _, conflict := range []bool{false, true} {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		first, err := NewKnownHosts()
		if err != nil {
			t.Fatal(err)
		}
		second, err := NewKnownHosts()
		if err != nil {
			t.Fatal(err)
		}
		saved := testPublicKey(t)
		pending := saved
		if conflict {
			pending = testPublicKey(t)
		}
		auth := &session.AuthContext{Prompt: func(context.Context, session.AuthRequest) (session.AuthResponse, error) {
			// A different tunnel completed its approval while this one was queued.
			return session.AuthResponse{Accept: true}, first.Add("example.com:2222", saved)
		}}
		err = second.VerifyHostKey(auth, 2, "example.com", "2222", pending)
		var failure *session.Failure
		if conflict {
			if !errors.As(err, &failure) || failure.Code != session.FailureHostKeyMismatch {
				t.Errorf("stale approval accepted a different key: %v", err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(first.path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(data), "[example.com]:2222 ") != 1 {
			t.Errorf("expected only the first approval in the file (conflict=%t)", conflict)
		}
		if err := second.VerifyHostKey(nil, 2, "example.com", "2222", saved); err != nil {
			t.Fatalf("original key did not survive: %v", err)
		}
	}
}

func TestKnownHostsAppendPreservesUnterminatedLastLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "known_hosts")
	first, second := testPublicKey(t), testPublicKey(t)
	line := knownhosts.Line([]string{"first.example:22"}, first)
	if err := os.WriteFile(path, []byte(line), 0600); err != nil {
		t.Fatal(err)
	}
	db := &KnownHosts{path: path}
	if err := db.Add("second.example:22", second); err != nil {
		t.Fatal(err)
	}
	check, err := knownhosts.New(path)
	if err != nil {
		t.Fatal(err)
	}
	addr := &net.TCPAddr{IP: net.IPv4zero, Port: 22}
	if err := check("first.example:22", addr, first); err != nil {
		t.Fatal(err)
	}
	if err := check("second.example:22", addr, second); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidHostFileIsNotTreatedAsUnknown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "known_hosts")
	const bad = "invalid line\n"
	if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	db := &KnownHosts{path: path}
	if err := db.Add("other.example:22", testPublicKey(t)); err == nil {
		t.Fatal("accepted malformed file")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != bad {
		t.Fatal("changed malformed file")
	}
}

func TestConcurrentApprovalsShareOneHostRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "known_hosts")
	key := testPublicKey(t)
	start := make(chan struct{})
	const tunnels = 8
	results := make(chan error, tunnels)
	for range tunnels {
		go func() {
			<-start
			results <- (&KnownHosts{path: path}).Add("example.com:22", key)
		}()
	}
	close(start)
	for range tunnels {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != knownhosts.Line([]string{"example.com:22"}, key)+"\n" {
		t.Fatalf("expected one complete record: %v", err)
	}
}
