//go:build darwin

package sftp

import "golang.org/x/sys/unix"

// RenameLocalNoReplace moves a local entry without granting permission to replace
// another.
func RenameLocalNoReplace(source, target string) error {
	return unix.RenamexNp(source, target, unix.RENAME_EXCL)
}
