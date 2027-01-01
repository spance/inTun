//go:build !windows

package terminal

import (
	"os"
	"os/exec"

	"github.com/creack/pty"
)

type process struct {
	*os.File
	cmd *exec.Cmd
}

func startProcess(cmd *exec.Cmd, cols, rows uint16) (*process, error) {
	master, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: cols, Rows: rows})
	if err != nil {
		return nil, err
	}
	return &process{File: master, cmd: cmd}, nil
}

func (p *process) Resize(cols, rows int) error {
	return pty.Setsize(p.File, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
}

func (p *process) wait() error { return p.cmd.Wait() }
func (p *process) kill() error { return p.cmd.Process.Kill() }
func (p *process) pid() int    { return p.cmd.Process.Pid }
