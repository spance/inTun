package wizard

import (
	"net"

	"github.com/spance/intun/internal/tui/components"
)

func remoteUDPBindRequiresConfirmation(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return true
	}
	ip := net.ParseIP(host)
	return ip == nil || !ip.IsLoopback()
}

func (f *tunnelForm) confirm(key string) Result {
	switch key {
	case "enter", "y":
		draft := f.pending
		f.pending = nil
		return Result{Next: components.ScreenMain, Submit: draft}
	case "esc", "n":
		f.pending = nil
	}
	return Result{Next: components.ScreenInputPort}
}

func (f tunnelForm) confirmation(width int) components.ModalView {
	pending := f.pending
	if pending == nil {
		return components.ModalView{}
	}
	return components.RenderModalSpec(width, components.ModalSpec{
		Title:    "Expose Remote UDP Port?",
		Severity: components.ModalWarning,
		Body: []string{
			"The remote intun process will bind a non-loopback UDP socket.",
			"Confirm that remote firewall and network exposure are intentional.",
		},
		Fields: []components.ModalField{
			{Label: "Direction", Value: "REMOTE UDP -> LOCAL UDP"},
			{Label: "Remote listen", Value: pending.Spec.RemoteAddr},
			{Label: "Local target", Value: pending.Spec.LocalAddr},
		},
		Actions: []components.ModalAction{
			{Key: "Enter/y", Label: "Expose"},
			{Key: "Esc/n", Label: "Edit"},
		},
	})
}
