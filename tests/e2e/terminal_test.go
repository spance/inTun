package e2e

import (
	"strings"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func TestTerminal(t *testing.T) {
	t.Run("HelpAndResize", func(t *testing.T) {
		w := lab.New(t, binary)
		out, err := w.Command("--version").Output()
		if err != nil {
			t.Fatal(err)
		}
		version, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "inTun ")
		if !ok || version == "" {
			t.Fatalf("unexpected version output: %q", out)
		}
		a := w.Start(t)
		a.Send("?")
		a.Expect(version, "Keys", "Esc")
		a.Send("?")
		a.Expect("No tunnels")
		a.Resize(28, 6)
		a.Expect("Resize to 32x8")
		a.Resize(100, 24)
		a.Expect("No tunnels", "Quit")
		a.Send("q")
		a.Exit()
	})
	t.Run("ManualValidation", func(t *testing.T) {
		a := lab.New(t, binary).Start(t)
		a.Send("c")
		a.Expect("Connect to SSH Host")
		a.Send("test@127.0.0.1:99999" + terminal.Enter)
		a.Expect("invalid SSH port")
		a.Send(terminal.Esc)
		a.Expect("No tunnels")
		a.Send("q")
		a.Exit()
	})
	t.Run("FilterAndClear", func(t *testing.T) {
		w := lab.New(t, binary)
		w.Config(t, "Host first\n User test\n HostName 127.0.0.1\nHost second\n #!! GroupLabels build\n User test\n HostName 127.0.0.1\n")
		a := w.Start(t)
		a.Send("c")
		a.Expect("Select Host", "first", "second")
		a.Send("/build")
		a.Until("only matching label", func(s string) bool { return strings.Contains(s, "second") && !strings.Contains(s, "first") })
		a.Send(terminal.Esc)
		a.Expect("first", "second")
		a.Send("q")
		a.Expect("No tunnels")
		a.Send("q")
		a.Exit()
	})
}
