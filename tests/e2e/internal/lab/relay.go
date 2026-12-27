package lab

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// RelayHost accepts SSH public key or a fixture-only password. Only a
// loopback intun relay can be launched; the exec request never reaches a shell.
type RelayHost struct {
	Password    string
	BeforeReady <-chan struct{}
	Requested   chan<- string
	Failure     string
}

func (s *Endpoint) Relay(t *testing.T, opts RelayHost) {
	cfg := &ssh.ServerConfig{}
	if opts.Password != "" {
		cfg.PasswordCallback = func(_ ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if string(password) != opts.Password {
				return nil, errors.New("fixture password rejected")
			}
			return nil, nil
		}
	} else {
		cfg.PublicKeyCallback = func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if !bytes.Equal(key.Marshal(), s.identity.PublicKey().Marshal()) {
				return nil, errors.New("unexpected test identity")
			}
			return nil, nil
		}
	}
	cfg.AddHostKey(s.host)
	ctx := t.Context()
	s.serve(t, func(raw *net.TCPConn) {
		conn, channels, requests, err := ssh.NewServerConn(raw, cfg)
		if err != nil {
			return
		}
		defer conn.Close()
		go ssh.DiscardRequests(requests)
		for req := range channels {
			if req.ChannelType() != "session" {
				_ = req.Reject(ssh.UnknownChannelType, "expected session")
				continue
			}
			ch, in, err := req.Accept()
			if err != nil {
				return
			}
			s.runRelay(ctx, ch, in, opts)
		}
	})
}

func (s *Endpoint) runRelay(ctx context.Context, ch ssh.Channel, requests <-chan *ssh.Request, opts RelayHost) {
	defer ch.Close()
	req := <-requests
	var payload struct{ Command string }
	if req == nil || req.Type != "exec" || ssh.Unmarshal(req.Payload, &payload) != nil {
		return
	}
	args := strings.Fields(payload.Command)
	if len(args) != 6 || args[0] != "intun" || args[1] != "relay" || args[2] != "udp" ||
		(args[3] != "target" && args[3] != "listen") || args[4] != "--address-token" {
		_ = req.Reply(false, nil)
		return
	}
	decoded, err := base64.RawURLEncoding.DecodeString(args[5])
	addr, parseErr := netip.ParseAddrPort(string(decoded))
	if err != nil || parseErr != nil || !addr.Addr().IsLoopback() {
		_ = req.Reply(false, nil)
		return
	}
	if err = req.Reply(true, nil); err != nil {
		return
	}
	if opts.Requested != nil {
		select {
		case opts.Requested <- args[3] + " " + addr.String():
		case <-ctx.Done():
			return
		}
	}
	if opts.BeforeReady != nil {
		select {
		case <-opts.BeforeReady:
		case <-ctx.Done():
			return
		}
	}
	switch opts.Failure {
	case "missing":
		_, _ = io.WriteString(ch.Stderr(), "intun: not found")
		return
	case "malformed":
		_, _ = io.WriteString(ch, "not a valid relay header")
		return
	}
	cmd := s.Command(args[1:]...)
	cmd.Dir = s.Remote
	// Don't let exec.Wait depend on the client closing stdin. A failed
	// listener exits before Ready while the client is still waiting for EOF.
	input, err := cmd.StdinPipe()
	if err != nil {
		return
	}
	cmd.Stdout, cmd.Stderr = ch, ch.Stderr()
	cmd.WaitDelay = time.Second
	if err := cmd.Start(); err != nil {
		return
	}
	go func() {
		_, _ = io.Copy(input, ch)
		_ = input.Close()
	}()
	stop := context.AfterFunc(ctx, func() { _ = cmd.Process.Kill() })
	defer stop()
	_ = cmd.Wait()
}
