package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/logging"
	"github.com/spance/intun/internal/monitor"
	"github.com/spance/intun/internal/platform"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui"
	"github.com/spance/intun/internal/tunnel"
	"github.com/spance/intun/internal/udprelay"
)

var Version = "dev"

func main() {
	cmd := command{
		relayInput: os.Stdin,
		stdout:     os.Stdout,
		stderr:     os.Stderr,
		startUI:    func(model tea.Model) (tea.Model, error) { return tea.NewProgram(model).Run() },
	}
	if err := errors.Join(cmd.run(os.Args[1:]), logging.Close()); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

type command struct {
	relayInput io.Reader
	stdout     io.Writer
	stderr     io.Writer
	startUI    func(tea.Model) (tea.Model, error)
}

func (cmd command) run(args []string) error {
	if len(args) == 1 && args[0] == "--version" {
		_, err := fmt.Fprintln(cmd.stdout, "inTun", Version)
		return err
	}
	// The hidden relay speaks a binary protocol; never initialize the UI or write notices to stdout.
	if len(args) > 0 && args[0] == "relay" {
		if err := udprelay.RunCommand(context.Background(), args[1:], cmd.relayInput, cmd.stdout, cmd.stderr); err != nil {
			return fmt.Errorf("UDP relay failed: %w", err)
		}
		return nil
	}

	stopResources := logging.StartResourceLog()
	defer stopResources()
	hosts, err := config.ParseSSHConfig()
	if err != nil {
		fmt.Fprintf(cmd.stderr, "Warning: failed to parse ssh config: %v\nYou can still create tunnels manually.\n\n", err)
	}

	history := openTunnelHistory()
	defer history.Close()
	prompts := make(session.Prompts, 10)
	manager := tunnel.NewManager(tunnel.Dependencies{
		Executor: platform.NewExecutor(),
		History:  history,
		Auth: &session.AuthContext{
			Prompt:  prompts.Ask,
			Timeout: 30 * time.Second,
		},
	})
	defer manager.StopAll()

	mon := monitor.NewMonitor(manager, time.Second)
	mon.Start()
	defer mon.Stop()

	model := tui.NewModel(hosts, manager, prompts, Version)
	final, err := cmd.startUI(model)
	// Tea returns a value model. The last one owns any active SFTP client;
	// before the first update the initial model still owns the auth listener.
	closer, ok := final.(io.Closer)
	if !ok {
		closer = model
	}
	return errors.Join(err, closer.Close())
}

func openTunnelHistory() *tunnel.History {
	dir, err := os.UserConfigDir()
	if err != nil {
		logging.Default().Warn("tunnel history is only available for this session", "error", err)
		return tunnel.OpenHistory("")
	}
	return tunnel.OpenHistory(filepath.Join(dir, "intun", "tunnel-history"))
}
