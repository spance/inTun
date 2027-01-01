package terminal

import (
	"os"
	"os/exec"
	"syscall"

	"github.com/charmbracelet/x/conpty"
	"golang.org/x/sys/windows"
)

type process struct {
	*conpty.ConPty
	child *os.Process
}

// ConPTY must be attached at CreateProcess time. Redirecting stdin/stdout
// alone would not exercise Windows console input or real buffer resizes.
func startProcess(cmd *exec.Cmd, cols, rows uint16) (*process, error) {
	pt, err := conpty.New(int(cols), int(rows), 0)
	if err != nil {
		return nil, err
	}
	pid, handle, err := pt.Spawn(cmd.Path, cmd.Args, &syscall.ProcAttr{Dir: cmd.Dir, Env: cmd.Env})
	if err != nil {
		_ = pt.Close()
		return nil, err
	}
	// FindProcess acquires a separate waitable handle. Keep the original
	// alive until the lookup to preclude PID reuse after an early exit.
	defer windows.CloseHandle(windows.Handle(handle))
	child, err := os.FindProcess(pid)
	if err != nil {
		_ = windows.TerminateProcess(windows.Handle(handle), 1)
		_ = pt.Close()
		return nil, err
	}
	return &process{ConPty: pt, child: child}, nil
}

func (p *process) kill() error { return p.child.Kill() }
func (p *process) pid() int    { return p.child.Pid }

func (p *process) wait() error {
	state, err := p.child.Wait()
	if err != nil {
		return err
	}
	if !state.Success() {
		return &exec.ExitError{ProcessState: state}
	}
	return nil
}
