package udprelay

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
)

func TestBusyListenerSendsSessionErrorInsteadOfReady(t *testing.T) {
	occupied, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	addr := occupied.LocalAddr().String()
	var out bytes.Buffer
	if err := serveListener(t.Context(), bytes.NewReader(nil), &out, addr); err == nil {
		t.Fatal("started a relay on an occupied port")
	}
	frame, err := ReadFrame(&out)
	if err != nil || frame.Type != FrameError || frame.AssociationID != 0 ||
		!strings.Contains(string(frame.Payload), addr) || out.Len() != 0 {
		t.Fatalf("expected a single bind failure, got %+v, %v", frame, err)
	}
}

func TestCommandRejectsInvalidInputBeforeReady(t *testing.T) {
	token := base64.RawURLEncoding.EncodeToString([]byte("127.0.0.1:0"))
	for _, args := range [][]string{
		{"udp", "other"},
		{"udp", "target", "--unknown"},
		{"udp", "listen", "--address-token", token, "unexpected"},
		{"udp", "listen", "--address-token", base64.RawURLEncoding.EncodeToString([]byte("[::1"))},
	} {
		var out bytes.Buffer
		err := RunCommand(t.Context(), args, bytes.NewReader(nil), &out, io.Discard)
		if err == nil || out.Len() != 0 {
			t.Fatalf("unexpected output for %v: %v (%d bytes)", args, err, out.Len())
		}
	}
}

func TestCommandStartupCancellationAndWriteFailure(t *testing.T) {
	for _, role := range []string{"target", "listen"} {
		t.Run(role, func(t *testing.T) {
			token := base64.RawURLEncoding.EncodeToString([]byte("127.0.0.1:0"))
			args := []string{"udp", role, "--address-token", token}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			var out bytes.Buffer
			if err := RunCommand(ctx, args, bytes.NewReader(nil), &out, io.Discard); !errors.Is(err, context.Canceled) || out.Len() != 0 {
				t.Fatal("cancelled relay signalled readiness")
			}

			// The remote side lost its stdout before the Ready frame.
			reader, writer := io.Pipe()
			_ = reader.Close()
			defer writer.Close()
			closer := &testCloser{}
			input := struct {
				io.Reader
				io.Closer
			}{bytes.NewReader(nil), closer}
			err := RunCommand(t.Context(), args, input, writer, io.Discard)
			if !errors.Is(err, io.ErrClosedPipe) || closer.count != 1 {
				t.Fatalf("startup: err=%v closes=%d", err, closer.count)
			}
		})
	}
}
