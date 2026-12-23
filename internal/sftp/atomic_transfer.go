package sftp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

func (localSide) stage(target string, replace bool) (stagedFile, error) {
	existing, err := checkDestination(os.Lstat, target, replace)
	if err != nil {
		return stagedFile{}, err
	}
	dir := filepath.Dir(target)

	file, err := os.CreateTemp(dir, "."+filepath.Base(target)+".intun-*")
	if err != nil {
		return stagedFile{}, err
	}
	temp := file.Name()
	mode := os.FileMode(0644)
	if existing != nil {
		mode = existing.Mode().Perm()
	}
	if err := file.Chmod(mode); err != nil {
		_ = file.Close()
		_ = os.Remove(temp)
		return stagedFile{}, err
	}
	return stagedFile{
		WriteCloser: file,
		flush:       file.Sync,
		remove:      func() error { return os.Remove(temp) },
		commit: func(ctx context.Context) error {
			info, err := checkDestination(os.Lstat, target, replace)
			if err != nil {
				return err
			}
			if err := checkCanceled(ctx); err != nil {
				return err
			}
			if info == nil {
				return installLocalFile(temp, target)
			}
			return replaceLocalFile(temp, target)
		},
	}, nil
}

func (r remoteSide) stage(target string, replace bool) (stagedFile, error) {
	existing, err := checkDestination(r.Lstat, target, replace)
	if err != nil {
		return stagedFile{}, err
	}
	_, canReplace := r.HasExtension("posix-rename@openssh.com")
	if existing != nil && !canReplace {
		return stagedFile{}, ErrAtomicRemoteReplaceUnsupported
	}
	suffix, err := randomTransferSuffix()
	if err != nil {
		return stagedFile{}, err
	}
	temp := path.Join(path.Dir(target), "."+RemoteBase(target)+".intun-"+suffix)
	writer, err := r.Create(temp)
	if err != nil {
		return stagedFile{}, err
	}
	return stagedFile{
		WriteCloser: writer,
		remove:      func() error { return r.Remove(temp) },
		commit: func(ctx context.Context) error {
			info, err := checkDestination(r.Lstat, target, replace)
			if err != nil {
				return err
			}
			if err := checkCanceled(ctx); err != nil {
				return err
			}
			if info == nil {
				return r.Rename(temp, target)
			}
			if !canReplace {
				return ErrAtomicRemoteReplaceUnsupported
			}
			return r.PosixRename(temp, target)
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
		return nil, fmt.Errorf("destination is a %s", nonRegularFileReason(info))
	default:
		return info, nil
	}
}

func randomTransferSuffix() (string, error) {
	var data [8]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(data[:]), nil
}
