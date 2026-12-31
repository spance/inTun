package pages

import (
	"strings"

	"github.com/spance/intun/tests/e2e/internal/terminal"
)

// OpenFiles checks the fixture marker before any write is allowed.
func (a App) OpenFiles(marker string) {
	a.Send("f")
	a.Expect("SFTP", "LOCAL", "REMOTE", marker)
}

func (a App) SelectFirst(remote bool, name string) {
	side := "LOCAL"
	if remote {
		a.Send("\t")
		side = "REMOTE"
	}
	a.Send(terminal.Home + terminal.Down)
	a.Expect(side+"  selected", name, "› "+name)
}

func (a App) Rename(name string) {
	a.Send("n")
	a.Expect("Rename:")
	a.Send(terminal.Clear + name + terminal.Enter)
}

func (a App) CloseFiles() {
	a.Send("q")
	a.Expect("Running", "TUNNELS")
}

func (a App) Dismiss(keys string) {
	a.Send(keys)
	a.Until("back in file browser", func(s string) bool {
		return strings.Contains(s, "SFTP") && strings.Contains(s, "selected") && !strings.Contains(s, "[Enter/Esc] OK")
	})
}
