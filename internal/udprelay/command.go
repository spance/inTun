package udprelay

import (
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"net"
)

// RunCommand dispatches the hidden SSH relay command; stdout is reserved for frames.
func RunCommand(ctx context.Context, args []string, input io.Reader, output, stderr io.Writer) error {
	if len(args) < 2 || args[0] != "udp" || (args[1] != "target" && args[1] != "listen") {
		return fmt.Errorf("usage: intun relay udp <target|listen> --address-token <token>")
	}
	mode := args[1]
	flags := flag.NewFlagSet("relay udp "+mode, flag.ContinueOnError)
	flags.SetOutput(stderr)
	token := flags.String("address-token", "", "encoded UDP address")
	if err := flags.Parse(args[2:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected UDP relay arguments")
	}
	address, err := decodeAddressToken(*token)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if mode == "target" {
		return ServeTargetStream(ctx, input, output, address, RelayOptions{})
	}
	return serveListener(ctx, input, output, address)
}

func serveListener(ctx context.Context, input io.Reader, output io.Writer, listenAddr string) error {
	resolved, err := net.ResolveUDPAddr("udp", listenAddr)
	if err != nil {
		return fmt.Errorf("resolve UDP listen address: %w", err)
	}
	listener, err := net.ListenUDP("udp", resolved)
	if err != nil {
		// A session-level error before Ready distinguishes a failed bind
		// from an absent or incompatible relay. Preserve the local cause
		// for stderr even if the SSH channel has already closed.
		_ = WriteFrame(output, Frame{Type: FrameError, Payload: []byte(err.Error())})
		return fmt.Errorf("listen UDP: %w", err)
	}
	transport := NewStreamTransport(input, output, streamClosers(input, output)...)
	if err := transport.WriteFrame(Frame{Type: FrameReady, Payload: []byte(listener.LocalAddr().String())}); err != nil {
		_ = listener.Close()
		_ = transport.Close()
		return fmt.Errorf("write relay ready frame: %w", err)
	}
	return NewPeerRelay(listener, transport, RelayOptions{}, PeerHooks{}).Serve(ctx)
}

func decodeAddressToken(token string) (string, error) {
	if token == "" {
		return "", fmt.Errorf("missing --address-token")
	}
	address, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", fmt.Errorf("invalid address token: %w", err)
	}
	if len(address) == 0 {
		return "", fmt.Errorf("empty address token")
	}
	return string(address), nil
}
