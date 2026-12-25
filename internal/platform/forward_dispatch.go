package platform

import (
	"fmt"

	"github.com/spance/intun/internal/session"
)

type forwarder interface {
	Start(conn *SSHConnection, spec session.ForwardSpec) error
}

func (e *SSHExecutor) startForward(conn *SSHConnection, spec session.ForwardSpec) error {
	forwarder, err := e.forwarderFor(spec)
	if err != nil {
		return err
	}
	return forwarder.Start(conn, spec)
}

func (e *SSHExecutor) forwarderFor(spec session.ForwardSpec) (forwarder, error) {
	switch spec.Protocol {
	case session.TCP:
		return tcpForwarder{}, nil
	case session.UDP:
		if spec.Type == session.Dynamic {
			return nil, fmt.Errorf("UNSUPPORTED_FORWARD: %s over UDP", spec.Type)
		}
		return udpForwarder{}, nil
	default:
		return nil, fmt.Errorf("UNKNOWN_NETWORK_PROTOCOL: %s", spec.Protocol)
	}
}
