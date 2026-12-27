package tui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/prompt"
	"github.com/spance/intun/internal/tui/tunnels"
	"github.com/spance/intun/internal/tui/wizard"
	"github.com/spance/intun/internal/tunnel"
)

const (
	minTermWidth  = 32
	minTermHeight = 8
)

// Model owns application state for the lifetime of a single Tea program.
type Model struct {
	manager *tunnel.Manager
	appState
	runtimeState
	noticeState
	auth   prompt.Model
	list   tunnels.List
	create wizard.Model
	files  fileBrowser
	help   help.Model
}

type tickMsg struct{ at time.Time }

func nextTick() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg{at: t} })
}

type sizeMsg struct {
	width  int
	height int
}

// NewModel borrows the tunnel manager and listens to its authentication queue.
func NewModel(hosts []config.Host, manager *tunnel.Manager, prompts <-chan session.AuthRequest, version string) Model {
	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	return Model{
		manager: manager,
		appState: appState{
			screen:  components.ScreenMain,
			width:   components.DefaultWidth,
			version: version,
		},
		create: wizard.New(hosts, manager.RecentForwards),
		list:   tunnels.New(manager),
		auth:   prompt.New(prompts),
		runtimeState: runtimeState{
			cancelCtx:  cancelCtx,
			cancelFunc: cancelFunc,
		},
		files: newFileBrowser(),
		help:  newHelp(),
	}
}

// Init schedules the first sampling tick and the single prompt receiver.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		nextTick(),
		m.auth.Listen(m.cancelCtx),
	)
}

// Close cancels pending UI work and releases any active file session.
func (m Model) Close() error {
	if m.cancelFunc != nil {
		m.cancelFunc()
	}
	if client := m.files.detach(); client != nil {
		return client.CloseAfterCancel()
	}
	return nil
}
