//go:build linux

package sftp

import "golang.org/x/sys/unix"

// RenameLocalNoReplace moves a local entry without granting permission to replace
// another.
func RenameLocalNoReplace(source, target string) error {
	return unix.Renameat2(unix.AT_FDCWD, source, unix.AT_FDCWD, target, unix.RENAME_NOREPLACE)
}
