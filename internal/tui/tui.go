package tui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/config"
	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/tunnel"
)

const (
	minTermWidth   = 32
	minTermHeight  = 8
	defaultWidth   = 120
	defaultHeight  = 30
	hostListHeight = 30
	typeListHeight = 12
)

type Screen int

const (
	ScreenMain Screen = iota
	ScreenSelectHost
	ScreenInputHost
	ScreenSelectType
	ScreenInputPort
	ScreenSFTP
)

type Model struct {
	manager *tunnel.Manager
	appState
	runtimeState
	noticeState
	auth   authModel
	list   tunnelList
	create tunnelWizard
	files  fileBrowser
	help   help.Model
}

func (m *noticeState) setStatusMsg(msg string) {
	m.statusMsg = msg
	m.statusTicks = 3
	m.statusConfirm = false
}

func (m *noticeState) setStatusConfirm(msg string) {
	m.statusMsg = msg
	m.statusTicks = 0
	m.statusConfirm = true
}

type tickMsg struct{ at time.Time }

func nextTick() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg{at: t} })
}

type sizeMsg struct {
	width  int
	height int
}

func NewModel(hosts []config.Host, manager *tunnel.Manager, prompts <-chan session.AuthRequest, version string) Model {
	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	return Model{
		manager: manager,
		appState: appState{
			screen:  ScreenMain,
			width:   defaultWidth,
			version: version,
		},
		create: newTunnelWizard(hosts, manager.RecentForwards),
		list:   newTunnelList(manager),
		auth:   authModel{inbox: prompts},
		runtimeState: runtimeState{
			cancelCtx:  cancelCtx,
			cancelFunc: cancelFunc,
		},
		files: newFileBrowser(),
		help:  newHelp(),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		nextTick(),
		m.auth.listen(m.cancelCtx),
	)
}

func (m Model) Close() error {
	if m.cancelFunc != nil {
		m.cancelFunc()
	}
	if client := m.files.detach(); client != nil {
		return client.Close()
	}
	return nil
}
