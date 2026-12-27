package probe

import (
	"bytes"
	"net"
	"net/netip"
	"runtime"
	"testing"
	"time"
)

type Echo struct {
	Addr    string
	sources chan netip.AddrPort
}

func UDPServer(t *testing.T) *Echo {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	echo := &Echo{Addr: conn.LocalAddr().String(), sources: make(chan netip.AddrPort, 2)}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 65535)
		for {
			n, peer, err := conn.ReadFromUDPAddrPort(buf)
			if err != nil {
				return
			}
			select {
			case echo.sources <- peer:
			default:
			}
			if _, err = conn.WriteToUDPAddrPort(buf[:n], peer); err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { _ = conn.Close(); <-done })
	return echo
}

// Exchange sends both messages before reading either response. A shared
// association or a split/coalesced datagram cannot satisfy these checks.
func (e *Echo) Exchange(t *testing.T, listen string) {
	t.Helper()
	peers := [2]net.Conn{}
	for i := range peers {
		c, err := net.Dial("udp4", listen)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		peers[i] = c
	}
	buf := make([]byte, 65535)
	sizes := []int{17, 0, 1400, 8192}
	// macOS can reject a 32 KiB datagram at the sender before it reaches the relay.
	if runtime.GOOS != "darwin" {
		sizes = append(sizes, 32768)
	}
	for _, n := range sizes {
		data := [][]byte{bytes.Repeat([]byte{1}, n), bytes.Repeat([]byte{2}, n+1)}
		for i, c := range peers {
			_ = c.SetDeadline(time.Now().Add(4 * time.Second))
			if _, err := c.Write(data[i]); err != nil {
				t.Fatal(err)
			}
		}
		for i, c := range peers {
			size, err := c.Read(buf)
			if err != nil || !bytes.Equal(buf[:size], data[i]) {
				t.Fatalf("datagram peer=%d size=%d want=%d err=%v", i, size, len(data[i]), err)
			}
		}
		var first netip.AddrPort
		for i := range peers {
			select {
			case source := <-e.sources:
				if i == 1 && first == source {
					t.Fatal("two clients shared one target socket")
				}
				first = source
			case <-time.After(4 * time.Second):
				t.Fatal("response did not come from the UDP target")
			}
		}
	}
}
