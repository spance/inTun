package session

import "fmt"

// TunnelType identifies the listener side or a dynamic SOCKS listener.
type TunnelType int

const (
	Local TunnelType = iota
	Remote
	Dynamic
)

// String returns the display name, or Unknown for an invalid value.
func (t TunnelType) String() string {
	switch t {
	case Local:
		return "Local"
	case Remote:
		return "Remote"
	case Dynamic:
		return "Dynamic"
	default:
		return "Unknown"
	}
}

// NetworkProtocol describes the payload, not the underlying SSH transport.
type NetworkProtocol int

const (
	TCP NetworkProtocol = iota
	UDP
)

// String returns the display name, or Unknown for an invalid value.
func (p NetworkProtocol) String() string {
	switch p {
	case TCP:
		return "TCP"
	case UDP:
		return "UDP"
	default:
		return "Unknown"
	}
}

// ForwardSpec keeps addresses on their physical sides. Remote listens on RemoteAddr;
// Local and Dynamic listen on LocalAddr.
type ForwardSpec struct {
	Type       TunnelType
	Protocol   NetworkProtocol
	LocalAddr  string
	RemoteAddr string
}

// Validate checks address syntax and mode compatibility without opening sockets.
func (s ForwardSpec) Validate() error {
	if s.Type < Local || s.Type > Dynamic {
		return fmt.Errorf("unknown tunnel type: %d", s.Type)
	}
	if s.Protocol < TCP || s.Protocol > UDP {
		return fmt.Errorf("unknown network protocol: %d", s.Protocol)
	}
	if s.LocalAddr == "" {
		return fmt.Errorf("local address is required")
	}
	addressOptions := ForwardAddressOptions{AllowHost: true, AllowZeroPort: true}
	if _, err := ParseForwardAddress(s.LocalAddr, addressOptions); err != nil {
		return fmt.Errorf("invalid local address: %w", err)
	}
	if s.Type != Dynamic && s.RemoteAddr == "" {
		return fmt.Errorf("remote address is required")
	}
	if s.Type != Dynamic {
		if _, err := ParseForwardAddress(s.RemoteAddr, addressOptions); err != nil {
			return fmt.Errorf("invalid remote address: %w", err)
		}
	}
	if s.Protocol == UDP && s.Type == Dynamic {
		return fmt.Errorf("%s UDP forwarding is not supported", s.Type)
	}
	return nil
}
