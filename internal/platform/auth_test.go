package platform

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
	"golang.org/x/crypto/ssh"
)

func TestExpandSSHPathAndLoadPrivateKeyErrors(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("home unavailable: %v", err)
	}
	if got := expandPathAndEnv("~/identity"); got != filepath.Join(home, "identity") {
		t.Fatalf("expandPathAndEnv = %q, want home identity", got)
	}
	if got := expandPathAndEnv("/tmp/identity"); got != "/tmp/identity" {
		t.Fatalf("absolute expandPathAndEnv = %q", got)
	}
	cfg := &session.SSHConfig{Host: "server.example.com", Port: "2222", User: "remote-user"}
	wantTokenPath := filepath.Join(home, ".ssh", "server.example.com-2222-remote-user-%")
	if got := expandSSHPath("%d/.ssh/%h-%p-%r-%%", cfg); got != wantTokenPath {
		t.Fatalf("expandSSHPath = %q, want %q", got, wantTokenPath)
	}

	exec := &SSHExecutor{}
	if _, err := exec.loadPrivateKeyWithPrompt(filepath.Join(t.TempDir(), "missing"), nil, 0, "", ""); err == nil {
		t.Fatal("loadPrivateKeyWithPrompt should reject missing file")
	}
	invalid := filepath.Join(t.TempDir(), "bad-key")
	if err := os.WriteFile(invalid, []byte("not a key"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.loadPrivateKeyWithPrompt(invalid, nil, 0, "", ""); err == nil {
		t.Fatal("loadPrivateKeyWithPrompt should reject invalid key content")
	}
}

func TestGetAuthMethodsRequiresAvailableMethod(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SSH_AUTH_SOCK", "")

	exec := &SSHExecutor{}
	cfg := &session.SSHConfig{User: "user", Host: "host"}
	if _, _, err := exec.getAuthMethods(cfg, nil, 1); err == nil || !strings.Contains(err.Error(), "no auth methods") {
		t.Fatalf("getAuthMethods without keys/auth context error = %v, want no auth methods", err)
	}

	methods, closers, err := exec.getAuthMethods(cfg, &session.AuthContext{
		Prompt:  make(session.Prompts).Ask,
		Cancel:  context.Background(),
		Timeout: time.Second,
	}, 1)
	defer closeAll(closers)
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 2 {
		t.Fatalf("auth method count = %d, want password and keyboard-interactive", len(methods))
	}
}

func TestLoadEncryptedPrivateKeyPromptsForPassphrase(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(privateKey, "test", []byte("correct"))
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(t.TempDir(), "encrypted-key")
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requests := make(chan session.AuthRequest)
	go func() {
		for attempt := 0; attempt < 2; attempt++ {
			req := <-requests
			if req.Type != session.AuthRequestPassphrase || req.RetryCount != attempt {
				req.Response <- session.AuthResponse{}
				continue
			}
			passphrase := "wrong"
			if attempt == 1 {
				passphrase = "correct"
			}
			req.Response <- session.AuthResponse{Accept: true, Password: passphrase}
		}
	}()
	exec := &SSHExecutor{}
	signer, err := exec.loadPrivateKeyWithPrompt(keyPath, &session.AuthContext{
		Prompt:  session.Prompts(requests).Ask,
		Cancel:  ctx,
		Timeout: time.Second,
	}, 9, "user", "host")
	if err != nil {
		t.Fatal(err)
	}
	if signer == nil {
		t.Fatal("encrypted key did not produce a signer")
	}
}

func TestPromptPasswordCancellationAndResponse(t *testing.T) {
	exec := &SSHExecutor{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelReqCh := make(chan session.AuthRequest)
	_, err := exec.promptSecret(&session.AuthContext{Prompt: session.Prompts(cancelReqCh).Ask, Cancel: ctx, Timeout: time.Millisecond}, 7, session.AuthRequestPassword, "user@host", 0)
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("promptSecret cancelled error = %v", err)
	}

	reqCh := make(chan session.AuthRequest, 1)
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	go func() {
		req := <-reqCh
		if req.ID != 8 || req.Host != "user@host" || req.Type != session.AuthRequestPassword {
			req.Response <- session.AuthResponse{}
			return
		}
		req.Response <- session.AuthResponse{Accept: true, Password: "secret"}
	}()
	password, err := exec.promptSecret(&session.AuthContext{Prompt: session.Prompts(reqCh).Ask, Cancel: ctx, Timeout: time.Second}, 8, session.AuthRequestPassword, "user@host", 0)
	if err != nil {
		t.Fatal(err)
	}
	if password != "secret" {
		t.Fatalf("password = %q, want secret", password)
	}
}

func TestKeyboardInteractiveAsksEachQuestion(t *testing.T) {
	exec := &SSHExecutor{}
	reqCh := make(chan session.AuthRequest, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for range 2 {
			select {
			case req := <-reqCh:
				req.Response <- session.AuthResponse{Accept: true, Password: "answer-" + req.Question}
			case <-ctx.Done():
				return
			}
		}
	}()

	answers, err := exec.handleKeyboardInteractive(&session.AuthContext{Prompt: session.Prompts(reqCh).Ask, Cancel: ctx, Timeout: time.Second}, 1, "user", "host", []string{"one", "two"}, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal([]byte(strings.Join(answers, ",")), []byte("answer-one,answer-two")) {
		t.Fatalf("answers = %#v, want distinct answers", answers)
	}
}
