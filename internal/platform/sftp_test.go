package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	driver "github.com/pkg/sftp"
	"github.com/spance/intun/internal/sftp"
)

func TestSFTPConnectionErrors(t *testing.T) {
	fs := remoteFS{}
	for _, err := range []error{driver.ErrSSHFxConnectionLost, &driver.StatusError{Code: uint32(driver.ErrSSHFxNoConnection)}} {
		if !fs.Disconnected(fmt.Errorf("read remote: %w", err)) {
			t.Errorf("missed disconnect: %v", err)
		}
	}
	if fs.Disconnected(driver.ErrSSHFxFailure) || fs.Disconnected(os.ErrPermission) {
		t.Fatal("entry errors must remain recoverable")
	}
}

func verifySFTPRoundTrip(t *testing.T, client *sftp.Client, remotePath string) {
	t.Helper()
	local := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(local, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	upload := sftp.SyncRequest{Direction: sftp.SyncUpload, Source: local, Target: remotePath}
	plan, err := client.Plan(t.Context(), upload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Execute(t.Context(), plan, nil); !errors.Is(err, sftp.ErrOverwriteConfirmationRequired) {
		t.Fatalf("unconfirmed upload: %v", err)
	}
	if got, err := client.Preview(t.Context(), upload.Target); err != nil || got != "remote-data" {
		t.Fatalf("original remote content=%q err=%v", got, err)
	}
	if _, err := client.Execute(t.Context(), plan.Confirmed(), nil); err != nil {
		t.Fatal(err)
	}
	download := sftp.SyncRequest{Direction: sftp.SyncDownload, Source: upload.Target, Target: local + ".copy"}
	plan, err = client.Plan(t.Context(), download)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Execute(t.Context(), plan, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(download.Target); err != nil || string(got) != "new" {
		t.Fatalf("downloaded=%q err=%v", got, err)
	}
}
