package sftp

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
)

var (
	ErrOverwriteConfirmationRequired  = errors.New("destination now exists and overwrite was not confirmed")
	ErrAtomicRemoteReplaceUnsupported = errors.New("remote server does not support atomic file replacement")
)

// Staging and installation happen in the same directory. A failed copy
// removes only its temporary file, never the user's destination.
type stagedFile struct {
	io.WriteCloser
	flush  func() error
	commit func(context.Context) error
	remove func() error
}

// New files do not gain execute or shared write access. The destination's
// creation mask can further restrict read access inherited from the source.
func (e syncEntry) newFileMode() os.FileMode {
	return 0600 | (e.mode & 0044)
}

func (localSide) stage(e syncEntry) (stagedFile, error) {
	existing, err := checkDestination(os.Lstat, e.target, e.replace)
	if err != nil {
		return stagedFile{}, err
	}
	temp := filepath.Join(filepath.Dir(e.target), ".intun-"+rand.Text())
	mode := e.newFileMode()
	if existing != nil {
		mode = existing.Mode().Perm()
	}
	file, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return stagedFile{}, err
	}
	if existing != nil {
		if err := file.Chmod(mode); err != nil {
			return stagedFile{}, errors.Join(err, file.Close(), os.Remove(temp))
		}
	}
	return stagedFile{
		WriteCloser: file,
		flush:       file.Sync,
		remove:      func() error { return os.Remove(temp) },
		commit: func(ctx context.Context) error {
			info, err := recheckDestination(os.Lstat, e, existing)
			if err != nil {
				return err
			}
			if err := checkCanceled(ctx); err != nil {
				return err
			}
			if info == nil {
				return installLocalFile(temp, e.target)
			}
			return replaceLocalFile(temp, e.target)
		},
	}, nil
}

func (r remoteSide) stage(e syncEntry) (stagedFile, error) {
	existing, err := checkDestination(r.Lstat, e.target, e.replace)
	if err != nil {
		return stagedFile{}, err
	}
	_, canReplace := r.HasExtension("posix-rename@openssh.com")
	if existing != nil && !canReplace {
		return stagedFile{}, ErrAtomicRemoteReplaceUnsupported
	}
	temp := path.Join(path.Dir(e.target), ".intun-"+rand.Text())
	writer, err := r.CreateExclusive(temp)
	if err != nil {
		return stagedFile{}, err
	}
	if err := setUploadMode(writer, e, existing); err != nil {
		return stagedFile{}, errors.Join(fmt.Errorf("prepare upload permissions: %w", err), writer.Close(), r.Remove(temp))
	}
	return stagedFile{
		WriteCloser: writer,
		remove:      func() error { return r.Remove(temp) },
		commit: func(ctx context.Context) error {
			info, err := recheckDestination(r.Lstat, e, existing)
			if err != nil {
				return err
			}
			if err := checkCanceled(ctx); err != nil {
				return err
			}
			if info == nil {
				return r.Rename(temp, e.target)
			}
			return r.PosixRename(temp, e.target)
		},
	}, nil
}

func checkDestination(lstat func(string) (os.FileInfo, error), target string, replace bool) (os.FileInfo, error) {
	info, err := lstat(target)
	switch {
	case os.IsNotExist(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("inspect destination: %w", err)
	case !replace:
		return nil, ErrOverwriteConfirmationRequired
	case !isSyncableRegularFile(info):
		return nil, fmt.Errorf("destination is a %s", fileInfoKind(info))
	default:
		return info, nil
	}
}

func setUploadMode(file UploadFile, entry syncEntry, existing os.FileInfo) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	current := info.Mode().Perm()
	mode := current & entry.newFileMode()
	if existing != nil {
		mode = existing.Mode().Perm()
	}
	if current == mode {
		return nil
	}
	return file.Chmod(mode)
}

func recheckDestination(lstat func(string) (os.FileInfo, error), e syncEntry, existing os.FileInfo) (os.FileInfo, error) {
	// An approved file that was already missing when staging began must
	// still be missing at installation. Never undo a concurrent chmod.
	info, err := checkDestination(lstat, e.target, existing != nil)
	if err != nil {
		return nil, err
	}
	if existing != nil && (info == nil || info.Mode().Perm() != existing.Mode().Perm()) {
		return nil, errors.New("destination or its permissions changed during transfer")
	}
	return info, nil
}
