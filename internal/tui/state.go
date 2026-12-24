package tui

import "context"

type appState struct {
	screen      Screen
	width       int
	height      int
	version     string
	confirmQuit bool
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
