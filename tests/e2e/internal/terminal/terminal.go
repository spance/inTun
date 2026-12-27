// Package terminal connects a real child PTY to a VT emulator.
// Assertions are against the active screen, never the output transcript.
package terminal

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"charm.land/cvt"
	"github.com/creack/pty"
)

const (
	Enter   = "\r"
	Esc     = "\x1b"
	Down    = "\x1b[B"
	Up      = "\x1b[A"
	Home    = "\x1b[H"
	End     = "\x1b[F"
	Clear   = "\x15"
	Timeout = 8 * time.Second
)

type Terminal struct {
	t         *testing.T
	cmd       *exec.Cmd
	pt        *os.File
	vt        *cvt.Emulator
	mu        sync.Mutex
	changed   chan struct{}
	done      chan struct{}
	exitErr   error
	wg        sync.WaitGroup
	forbidden string
	violation bool
	started   time.Time
	trace     []string
	redact    *strings.Replacer
}

func Start(t *testing.T, cmd *exec.Cmd, redact *strings.Replacer) *Terminal {
	t.Helper()
	const w, h = 132, 32
	pt, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: w, Rows: h})
	if err != nil {
		t.Fatalf("start PTY: %v", err)
	}
	a := &Terminal{t: t, pt: pt, cmd: cmd, vt: cvt.NewEmulator(w, h), changed: make(chan struct{}, 1),
		done: make(chan struct{}), started: time.Now(), redact: redact}
	a.vt.SetScrollbackSize(0)
	// The terminal can answer capability requests while processing output.
	a.wg.Go(func() {
		_, _ = io.Copy(pt, a.vt)
		_, _ = io.Copy(io.Discard, a.vt)
	})
	a.wg.Go(a.read)
	go func() { a.exitErr = cmd.Wait(); close(a.done) }()
	t.Cleanup(a.cleanup)
	return a
}

func (a *Terminal) read() {
	buf := make([]byte, 32768)
	for {
		n, err := a.pt.Read(buf)
		if n > 0 {
			a.mu.Lock()
			_, _ = a.vt.Write(buf[:n])
			if a.forbidden != "" && strings.Contains(a.vt.String(), a.forbidden) {
				a.violation = true
			}
			a.mu.Unlock()
			select {
			case a.changed <- struct{}{}:
			default:
			}
		}
		if err != nil {
			return
		}
	}
}

func (a *Terminal) record(step string) {
	if len(a.trace) == 32 {
		a.trace = a.trace[1:]
	}
	a.trace = append(a.trace, fmt.Sprintf("%s %s", time.Since(a.started).Round(time.Millisecond), step))
}

// Send does not include input bytes in diagnostics. Input can contain a secret.
func (a *Terminal) Send(keys string) {
	a.t.Helper()
	if _, err := io.WriteString(a.pt, keys); err != nil {
		a.t.Fatal("PTY write failed")
	}
}

func (a *Terminal) Resize(w, h uint16) {
	a.t.Helper()
	a.record(fmt.Sprintf("resize %dx%d", w, h))
	a.mu.Lock()
	defer a.mu.Unlock()
	a.vt.Resize(int(w), int(h))
	if err := pty.Setsize(a.pt, &pty.Winsize{Cols: w, Rows: h}); err != nil {
		a.t.Fatal(err)
	}
}

func (a *Terminal) Exit() {
	a.t.Helper()
	a.record("wait for clean exit")
	select {
	case <-a.done:
		if a.exitErr != nil {
			a.t.Fatalf("process exit: %v", a.exitErr)
		}
	case <-time.After(Timeout):
		a.t.Fatal("process did not exit")
	}
}

func (a *Terminal) cleanup() {
	if a.t.Failed() {
		a.t.Log(a.redact.Replace(strings.Join(a.trace, "\n") + "\nLast screen:\n" + strings.TrimSpace(a.Screen())))
	}
	select {
	case <-a.done:
	default:
		_ = a.cmd.Process.Kill()
		<-a.done
	}
	_ = a.pt.Close()
	_ = a.vt.Close()
	a.wg.Wait()
}
