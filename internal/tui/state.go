package tui

import (
	"context"
	"time"
)

type appState struct {
	screen      Screen
	width       int
	height      int
	version     string
	confirmQuit bool
	showHelp    bool
	modalOffset int
}

type noticeState struct {
	err           error
	statusMsg     string
	statusTicks   int
	statusConfirm bool
}

type runtimeState struct {
	cancelCtx         context.Context
	cancelFunc        context.CancelFunc
	lastTrafficSample time.Time
}
