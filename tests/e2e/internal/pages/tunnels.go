// Package pages translates product actions to keys and screen observations.
package pages

import (
	"net"
	"strings"

	"github.com/spance/intun/tests/e2e/internal/terminal"
)

type Mode int

const (
	LocalTCP Mode = iota
	LocalUDP
	RemoteTCP
	RemoteUDP
	Dynamic
)

type App struct{ *terminal.Terminal }

func (a App) Choose(mode Mode) {
	a.Send("c")
	a.Expect("Select Host", "lab")
	a.Send(terminal.Enter)
	a.Expect("Select Tunnel Type")
	a.Send(terminal.Home + strings.Repeat(terminal.Down, int(mode)) + terminal.Enter)
	a.Expect("Tunnel Ports", [...]string{"Local Listen", "Local Listen", "Local Target", "Local Target", "SOCKS Proxy Port"}[mode])
}

// Map always takes the listener first. The product form asks for the local
// address first even when that address is the target.
func (a App) Map(mode Mode, listen, target string) {
	a.Choose(mode)
	if mode == Dynamic {
		_, port, _ := net.SplitHostPort(listen)
		a.Send(terminal.Clear + port + terminal.Enter)
		return
	}
	first, second, label := listen, target, "Remote Target"
	if mode == RemoteTCP || mode == RemoteUDP {
		first, second, label = target, listen, "Remote Listen"
	}
	a.Send(terminal.Clear + first + terminal.Enter)
	a.Expect(label)
	a.Send(terminal.Clear + second + terminal.Enter)
}
func (a App) Stop() {
	a.Send("s")
	a.Expect("Stopped", "Start")
}
func (a App) Quit() {
	a.Send("q")
	a.Exit()
}
func (a App) QuitActive() {
	a.Send("q")
	a.Expect("Confirm Exit")
	a.Send(terminal.Enter)
	a.Exit()
}
