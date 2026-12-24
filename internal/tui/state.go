package tui

import (
	"context"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/viewport"
)

type appState struct {
	screen  Screen
	width   int
	height  int
	version string
}

type tunnelListState struct {
	selectedIndex int
	trafficHist   map[int][]int64
	confirmQuit   bool
}

type noticeState struct {
	err           error
	statusMsg     string
	statusTicks   int
	statusConfirm bool
}

type runtimeState struct {
	cancelCtx  context.Context
	cancelFunc context.CancelFunc
}

type componentState struct {
	tunnelViewport viewport.Model
	help           help.Model
}
