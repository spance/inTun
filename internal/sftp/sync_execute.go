package sftp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
)

// ErrSyncConfirmationRequired rejects an unapproved directory transfer.
var ErrSyncConfirmationRequired = errors.New("directory sync was not confirmed")

// Execute applies only this client's planned paths. Progress is synchronous and must
// not reenter the client. On failure the report includes files already committed.
func (s *Client) Execute(ctx context.Context, plan SyncPlan, progress func(done, total int64, file string)) (TransferReport, error) {
	if err := checkCanceled(ctx); err != nil {
		return TransferReport{}, err
	}
	m := plan.manifest
	if m == nil || m.owner != s {
		return TransferReport{}, errors.New("invalid sync plan for this SFTP session")
	}
	if plan.NeedsConfirmation() {
		if m.summary.Overwrites.HasOverwrites() {
			return TransferReport{}, ErrOverwriteConfirmationRequired
		}
		return TransferReport{}, ErrSyncConfirmationRequired
	}
	fs, done, err := s.beginOperation(ctx)
	if err != nil {
		return TransferReport{}, err
	}
	defer done()
	src, dst := syncEndpoints(fs, m.summary.Direction)
	run := syncRun{src: src, dst: dst, total: m.summary.TotalBytes, progress: progress}
	report := plan.Summary().Preflight
	for i := 0; i < len(m.entries); {
		if err := checkCanceled(ctx); err != nil {
			return report, err
		}
		entry := m.entries[i]
		i++
		err := run.apply(ctx, entry, !m.summary.Recursive)
		if err == nil {
			if !entry.isDir() {
				report.FilesCopied++
				report.BytesCopied += entry.size
			}
			continue
		}
		if fatal := s.transferFailure(ctx, err); fatal != nil {
			return report, fatal
		}
		if !m.summary.Recursive {
			return report, err
		}
		report.addSkipped(entry.source, err)
		if entry.isDir() {
			i = entry.end
		}
	}
	return report, nil
}

// A run owns the buffer and progress counter, never the immutable plan.
type syncRun struct {
	src, dst    syncEndpoint
	total, sent int64
	progress    func(int64, int64, string)
	buf         []byte
}

func (r *syncRun) apply(ctx context.Context, entry syncEntry, single bool) error {
	if err := entry.checkSource(r.src); err != nil {
		return err
	}
	if entry.isDir() {
		return prepareDirectory(r.dst, entry.target)
	}
	if single {
		if dir := r.dst.parent(entry.target); dir != "." {
			if err := prepareDirectory(r.dst, dir); err != nil {
				return err
			}
		}
	}
	if r.buf == nil {
		r.buf = make([]byte, transferBufferSize)
	}
	start := r.sent
	name := filepath.Base(entry.source)
	return copyFile(ctx, r.src, r.dst, entry, r.buf, func(written int64) {
		r.sent = start + written
		if r.progress != nil {
			r.progress(r.sent, r.total, name)
		}
	})
}

// Recheck only the planned entries: never enumerate again after confirmation.
func (e syncEntry) checkSource(src syncEndpoint) error {
	info, err := src.Lstat(e.source)
	if err != nil {
		return fmt.Errorf("inspect source: %w", err)
	}
	if e.isDir() {
		if !info.IsDir() {
			return errors.New("source is no longer a directory")
		}
		return nil
	}
	if !isSyncableRegularFile(info) {
		return fmt.Errorf("source is a %s", fileInfoKind(info))
	}
	if info.Size() != e.size {
		return errors.New("source size changed since preflight")
	}
	if info.Mode().Perm() != e.mode {
		return errors.New("source permissions changed since preflight")
	}
	return nil
}

func prepareDirectory(dst syncEndpoint, target string) error {
	info, err := dst.Lstat(target)
	switch {
	case os.IsNotExist(err):
		return dst.MkdirAll(target)
	case err != nil:
		return fmt.Errorf("inspect directory: %w", err)
	case !info.IsDir():
		return fmt.Errorf("target exists as %s", fileInfoKind(info))
	default:
		return nil
	}
}

// A per-entry access failure is recoverable. Losing the session is not.
func (s *Client) transferFailure(ctx context.Context, err error) error {
	if canceled := checkCanceled(ctx); canceled != nil {
		return canceled
	}
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded, net.ErrClosed, io.ErrClosedPipe, io.EOF, io.ErrUnexpectedEOF} {
		if errors.Is(err, cause) {
			return err
		}
	}
	if fs, ok := s.client.(interface{ Disconnected(error) bool }); ok && fs.Disconnected(err) {
		return err
	}
	return nil
}
