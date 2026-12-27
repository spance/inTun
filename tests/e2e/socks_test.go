package e2e

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
)

func TestSOCKS(t *testing.T) {
	s := openSSH(t)
	a := pages.App{Terminal: s.Start(t)}
	proxy := probe.Address(t, "tcp")
	a.Map(pages.Dynamic, proxy, "")
	a.Expect("Running", "DYNAMIC")
	target := probe.HTTPServer(t)
	_, port, _ := net.SplitHostPort(target)
	for _, tc := range []struct{ name, addr string }{
		{"IPv4", target}, {"Domain", "localhost:" + port}, {"IPv6", probe.HTTP6Server(t)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := probe.HTTPVia(proxy, tc.addr, []byte("through socks")); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, tc := range []struct {
		name        string
		data, reply []byte
	}{
		{"NoSupportedMethod", []byte{5, 1, 2}, []byte{5, 255}},
		{"UnsupportedCommand", []byte{5, 1, 0, 5, 2, 0, 1}, []byte{5, 0, 5, 7}},
		{"InvalidAddressType", []byte{5, 1, 0, 5, 1, 0, 9}, []byte{5, 0, 5, 8}},
		{"InvalidPort", []byte{5, 1, 0, 5, 1, 0, 1, 127, 0, 0, 1, 0, 0}, []byte{5, 0, 5, 8}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := net.DialTimeout("tcp", proxy, 2*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(3 * time.Second))
			if _, err := c.Write(tc.data); err != nil {
				t.Fatal(err)
			}
			got := make([]byte, len(tc.reply))
			if _, err := io.ReadFull(c, got); err != nil || !bytes.Equal(got, tc.reply) {
				t.Fatalf("reply %x, err %v", got, err)
			}
		})
	}
	a.Stop()
	probe.Released(t, "tcp", proxy)
	a.Quit()
}
