package sftp

import (
	"context"
	"fmt"
	"io"
)

const transferBufferSize = 32 * 1024

func copyFile(ctx context.Context, src, dst syncEndpoint, entry syncEntry, buf []byte, progress func(int64)) error {
	reader, err := src.Open(entry.source)
	if err != nil {
		return fmt.Errorf("open source: %w", err)
	}
	stopReader := closeOnCancel(ctx, reader)
	defer func() {
		if stopReader() {
			_ = reader.Close()
		}
	}()

	file, err := dst.stage(entry.target, entry.replace)
	if err != nil {
		return fmt.Errorf("stage destination: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = file.remove()
		}
	}()

	stopWriter := closeOnCancel(ctx, file)
	err = copyWithContext(ctx, reader, file, buf, entry.size, progress)
	if err == nil && file.flush != nil {
		err = file.flush()
	}
	if stopWriter() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}
	if ctxErr := checkCanceled(ctx); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return fmt.Errorf("copy data: %w", err)
	}
	if err := file.commit(ctx); err != nil {
		return fmt.Errorf("install destination: %w", err)
	}
	committed = true
	return nil
}

func copyWithContext(ctx context.Context, r io.Reader, w io.Writer, buf []byte, size int64, progress func(int64)) error {
	var total int64
	for {
		if err := checkCanceled(ctx); err != nil {
			return err
		}
		n, readErr := r.Read(buf)
		if err := checkCanceled(ctx); err != nil {
			return err
		}
		if n > 0 {
			if int64(n) > size-total {
				return fmt.Errorf("source grew beyond %d planned bytes", size)
			}
			written, err := w.Write(buf[:n])
			total += int64(written)
			if err != nil {
				return err
			}
			if written != n {
				return io.ErrShortWrite
			}
			if progress != nil {
				progress(total)
			}
		}
		if readErr == io.EOF {
			if total != size {
				return fmt.Errorf("source size changed: expected %d bytes, read %d", size, total)
			}
			return checkCanceled(ctx)
		}
		if readErr != nil {
			return readErr
		}
	}
}

// The caller owns Close only if stop returns true. Otherwise wait until
// cancellation has closed the handle before cleaning up its temporary file.
func closeOnCancel(ctx context.Context, c io.Closer) func() bool {
	if ctx == nil || ctx.Done() == nil || c == nil {
		return func() bool { return true }
	}
	closed := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = c.Close()
		close(closed)
	})
	return func() bool {
		if stop() {
			return true
		}
		<-closed
		return false
	}
}
