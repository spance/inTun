package tui

import (
	"net"
)

func remoteUDPBindRequiresConfirmation(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return true
	}
	ip := net.ParseIP(host)
	return ip == nil || !ip.IsLoopback()
}

func (f *tunnelForm) confirm(key string) wizardResult {
	switch key {
	case "enter", "y":
		draft := f.pending
		f.pending = nil
		return wizardResult{next: ScreenMain, submit: draft}
	case "esc", "n":
		f.pending = nil
	}
	return wizardResult{next: ScreenInputPort}
}

func (f tunnelForm) confirmation(width int) ModalView {
	pending := f.pending
	if pending == nil {
		return ModalView{}
	}
	return renderModalSpec(width, ModalSpec{
		Title:    "Expose Remote UDP Port?",
		Severity: ModalWarning,
		Body: []string{
			"The remote intun process will bind a non-loopback UDP socket.",
			"Confirm that remote firewall and network exposure are intentional.",
		},
		Fields: []ModalField{
			{Label: "Direction", Value: "REMOTE UDP -> LOCAL UDP"},
			{Label: "Remote listen", Value: pending.spec.RemoteAddr},
			{Label: "Local target", Value: pending.spec.LocalAddr},
		},
		Actions: []ModalAction{
			{Key: "Enter/y", Label: "Expose"},
			{Key: "Esc/n", Label: "Edit"},
		},
	})
}
