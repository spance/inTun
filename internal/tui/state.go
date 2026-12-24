package tui

import (
	"context"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	"github.com/spance/intun/internal/sftp"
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

type sftpState struct {
	sftpClient          *sftp.Client
	sftpLocalDir        string
	sftpRemoteDir       string
	sftpLocalFiles      []sftp.FileEntry
	sftpRemoteFiles     []sftp.FileEntry
	sftpFocus           int
	sftpCursor          [2]int
	sftpScroll          [2]int
	sftpTransferring    bool
	sftpProgress        *sftp.ProgressInfo
	sftpPreview         string
	sftpPreviewing      bool
	sftpLoading         bool
	sftpLoadingLabel    string
	sftpOperationID     int
	sftpOperationCancel context.CancelFunc
	sftpCancel          context.CancelFunc
	sftpTransferID      int
	sftpTunnelID        int
	sftpHostLabel       string
	sftpDirection       string
	sftpPrevDone        int64
	sftpRenaming        bool
	sftpRenameInput     string
	sftpPendingPlan     *sftp.SyncPlan
}

type runtimeState struct {
	cancelCtx  context.Context
	cancelFunc context.CancelFunc
}

type componentState struct {
	spinner        spinner.Model
	spinnerActive  bool
	tunnelViewport viewport.Model
	help           help.Model
}
