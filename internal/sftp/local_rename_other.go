//go:build !darwin && !linux && !windows

package sftp

import (
	"fmt"
	"os"
)

func RenameLocalNoReplace(source, target string) error {
	if _, err := os.Lstat(target); err == nil {
		return fmt.Errorf("destination already exists")
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Rename(source, target)
}
