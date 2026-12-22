package session

import "testing"

func TestTCPForwardAddr(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want string
	}{
		{
			name: "plain port defaults to localhost",
			addr: "5551",
			want: "127.0.0.1:5551",
		},
		{
			name: "host and port are preserved",
			addr: "192.0.2.15:5551",
			want: "192.0.2.15:5551",
		},
		{
			name: "localhost and port are preserved",
			addr: "127.0.0.1:5551",
			want: "127.0.0.1:5551",
		},
		{
			name: "invalid port is still prefixed",
			addr: "not-a-port",
			want: "127.0.0.1:not-a-port",
		},
		{
			name: "overflow port is still prefixed",
			addr: "70000",
			want: "127.0.0.1:70000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ForwardAddress(tt.addr); got != tt.want {
				t.Fatalf("ForwardAddress(%q) = %q, want %q", tt.addr, got, tt.want)
			}
		})
	}
}

func TestParseForwardAddress(t *testing.T) {
	for _, tt := range []struct {
		input      string
		host, zero bool
		want       string
	}{
		{" 22 ", false, false, "127.0.0.1:22"},
		{"[::1]:22", true, false, "[::1]:22"},
		{"example.com:00080", true, false, "example.com:80"},
		{"127.0.0.1:0", true, true, "127.0.0.1:0"},
		{"", false, false, ""},
		{"0", false, false, ""},
		{"65536", false, false, ""},
		{"host:22", false, false, ""},
		{"host:0", true, false, ""},
		{":22", true, false, ""},
		{"::1:22", true, false, ""},
	} {
		got, err := ParseForwardAddress(tt.input, ForwardAddressOptions{AllowHost: tt.host, AllowZeroPort: tt.zero})
		if got != tt.want || (err != nil) != (tt.want == "") {
			t.Errorf("parse %q = %q, %v; want %q", tt.input, got, err, tt.want)
		}
	}
}
