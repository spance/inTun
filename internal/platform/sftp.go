package platform

import (
	"errors"
	"io"
	"os"

	driver "github.com/pkg/sftp"
	"github.com/spance/intun/internal/sftp"
)

type remoteFS struct{ *driver.Client }

func (fs remoteFS) Open(path string) (io.ReadCloser, error) { return fs.Client.Open(path) }
func (fs remoteFS) CreateExclusive(path string) (sftp.UploadFile, error) {
	return fs.Client.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL)
}

func (remoteFS) Disconnected(err error) bool {
	var status *driver.StatusError
	if errors.As(err, &status) {
		err = status.FxCode()
	}
	return errors.Is(err, driver.ErrSSHFxNoConnection) || errors.Is(err, driver.ErrSSHFxConnectionLost)
}

// NewSFTPClient opens a separately closable subsystem on the shared SSH transport.
func (c *SSHConnection) NewSFTPClient() (sftp.RemoteFS, error) {
	client := c.activeClient()
	if client == nil {
		return nil, errors.New("SSH_CONNECTION_LOST: connection not available")
	}
	remote, err := driver.NewClient(client)
	if err != nil {
		return nil, err
	}
	return remoteFS{remote}, nil
}
