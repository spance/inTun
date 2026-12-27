// Package browser owns SFTP panel selection and rendering. It never opens files
// or starts transfers; its caller owns the session and asynchronous operations.
package browser

import "github.com/spance/intun/internal/sftp"

// Model is the interactive state retained across terminal resizes.
type Model struct {
	Panels [2]Panel
	Focus  Side
	Drawer Drawer
}

// Frame borrows the model for one update or render on the UI goroutine.
type Frame struct {
	*Model
	Width, Height  int
	Loading        bool
	Label, Spinner string
	Transferring   bool
	Progress       *sftp.ProgressInfo
	Direction      string
}
