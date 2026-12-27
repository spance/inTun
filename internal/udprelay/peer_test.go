package udprelay

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"
)

func TestPeerAndTargetRelaysPreserveRemotePeerIsolation(t *testing.T) {
	target := startUDPEchoServer(t)
	peerConn, targetConn := net.Pipe()
	peerTransport := NewStreamTransport(peerConn, peerConn, peerConn)
	targetTransport := NewStreamTransport(targetConn, targetConn, targetConn)
	listener, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	peerDone := make(chan error, 1)
	targetDone := make(chan error, 1)
	go func() {
		peerDone <- NewPeerRelay(listener, peerTransport, RelayOptions{}, PeerHooks{}).Serve(ctx)
	}()
	go func() {
		targetDone <- ServeTarget(ctx, targetTransport, target, RelayOptions{}, TargetHooks{})
	}()

	clients := make([]net.Conn, 2)
	for i, message := range []string{"peer-one", "peer-two"} {
		client, err := net.Dial("udp", listener.LocalAddr().String())
		if err != nil {
			t.Fatal(err)
		}
		clients[i] = client
		if err := client.SetDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := client.Write([]byte(message)); err != nil {
			t.Fatal(err)
		}
		buffer := make([]byte, 64)
		n, err := client.Read(buffer)
		if err != nil {
			t.Fatal(err)
		}
		if string(buffer[:n]) != message {
			t.Fatalf("peer %d response = %q, want %q", i, buffer[:n], message)
		}
	}
	for _, client := range clients {
		_ = client.Close()
	}
	cancel()
	for name, done := range map[string]<-chan error{"peer": peerDone, "target": targetDone} {
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Fatalf("%s relay error = %v", name, err)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s relay did not stop", name)
		}
	}
}

func TestBusyPeerDoesNotPreventIdleExpiry(t *testing.T) {
	listener, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	transport := &scriptedFrameTransport{}
	relay := NewPeerRelay(listener, transport, RelayOptions{IdleTimeout: time.Minute, SweepInterval: 100 * time.Millisecond}, PeerHooks{})
	defer relay.Close()
	stale, err := relay.registry.Resolve(netip.MustParseAddrPort("192.0.2.1:1234"), time.Now().Add(-2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	active, err := net.DialUDP("udp4", nil, listener.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer active.Close()
	if _, err := active.Write([]byte("data")); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- relay.readDatagrams(t.Context()) }()
	defer func() {
		_ = relay.Close()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case <-tick.C:
			for _, f := range transport.Writes() {
				if f.Type == FrameClose && f.AssociationID == stale {
					if relay.registry.Len() != 1 {
						t.Fatal("busy sender should remain registered")
					}
					return
				}
			}
			if _, err := active.Write([]byte("data")); err != nil {
				t.Fatal(err)
			}
		case <-deadline:
			t.Fatal("continuous datagrams prevented an idle association from expiring")
		}
	}
}
