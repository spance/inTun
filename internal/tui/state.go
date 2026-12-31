package tui

import (
	"context"
	"time"

	"github.com/spance/intun/internal/tui/components"
)

type appState struct {
	screen      components.Screen
	width       int
	height      int
	version     string
	confirmQuit bool
	showHelp    bool
	modalOffset int
}

// Notice keeps display text separate from paths and other structured values.
type Notice struct {
	Title      string
	Severity   components.ModalSeverity
	Message    string
	Fields     []components.ModalField
	RequireAck bool
}

type noticeState struct {
	err         error
	notice      Notice
	statusTicks int
}

func (n *noticeState) setStatusMsg(msg string) {
	n.notice = Notice{Message: msg}
	n.statusTicks = 3
}

func (n *noticeState) setStatusConfirm(msg string, fields ...components.ModalField) {
	n.notice = Notice{Message: msg, Fields: fields, RequireAck: true}
	n.statusTicks = 0
}

func (n *noticeState) appendStatusError(detail string) {
	if n.notice.RequireAck {
		if n.notice.Severity != components.ModalDanger {
			n.notice.Severity = components.ModalWarning
		}
		n.notice.Message += "\n" + detail
		return
	}
	n.setStatusConfirm(detail)
}

type runtimeState struct {
	cancelCtx         context.Context
	cancelFunc        context.CancelFunc
	lastTrafficSample time.Time
}
