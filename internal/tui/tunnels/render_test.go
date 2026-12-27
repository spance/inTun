package tunnels

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
	"testing"
)

func TestTunnelRouteTextExplainsEndpointDirection(t *testing.T) {
	tests := []struct {
		name string
		tun  tunnel.Snapshot
		want string
	}{
		{
			name: "local forward",
			tun:  tunnel.Snapshot{Forward: session.ForwardSpec{Type: session.Local, Protocol: session.TCP, LocalAddr: "9090", RemoteAddr: "22"}},
			want: "127.0.0.1:9090 -> REMOTE 127.0.0.1:22",
		},
		{
			name: "remote forward",
			tun:  tunnel.Snapshot{Forward: session.ForwardSpec{Type: session.Remote, Protocol: session.TCP, LocalAddr: "127.0.0.1:22", RemoteAddr: "0.0.0.0:9090"}},
			want: "0.0.0.0:9090 -> LOCAL 127.0.0.1:22",
		},
		{
			name: "dynamic forward",
			tun:  tunnel.Snapshot{Forward: session.ForwardSpec{Type: session.Dynamic, Protocol: session.TCP, LocalAddr: "1080"}},
			want: "127.0.0.1:1080 -> SOCKS5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ansi.Strip(routeFor(tt.tun.Forward).render()); got != tt.want {
				t.Fatalf("tunnelRouteText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderTunnelRouteTextHighlightsEndpointLabels(t *testing.T) {
	rendered := routeFor(session.ForwardSpec{Type: session.Local, LocalAddr: "9090", RemoteAddr: "22"}).render()
	if ansi.Strip(rendered) == rendered {
		t.Fatal("endpoint labels should be highlighted")
	}
	if clean := ansi.Strip(rendered); clean != "127.0.0.1:9090 -> REMOTE 127.0.0.1:22" {
		t.Fatalf("rendered route changed visible text: %q", clean)
	}
}

func TestUDPTypeLabelIncludesProtocol(t *testing.T) {
	if got := tunnelTypeLabel(session.Local, session.UDP); got != "UDP LOCAL" {
		t.Fatalf("UDP type label = %q, want UDP LOCAL", got)
	}
	if got := tunnelTypeLabel(session.Local, session.TCP); got != "LOCAL" {
		t.Fatalf("TCP type label = %q, want LOCAL", got)
	}
	if got := tunnelTypeLabel(session.Remote, session.UDP); got != "UDP REMOTE" {
		t.Fatalf("remote UDP type label = %q, want UDP REMOTE", got)
	}
}
