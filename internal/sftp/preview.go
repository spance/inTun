package sftp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"
)

const previewLimit = 4096

// PreviewLocal reads a bounded preview of a regular local file.
func PreviewLocal(ctx context.Context, path string) (string, error) {
	data, err := readPreview(ctx, localSide{}, path)
	if err != nil {
		return "", err
	}
	if isBinaryBytes(data) {
		return "[binary file]", nil
	}
	return string(data), nil
}

// Preview reads a bounded remote preview while holding the operation slot.
func (s *Client) Preview(ctx context.Context, path string) (string, error) {
	fs, done, err := s.beginOperation(ctx)
	if err != nil {
		return "", err
	}
	defer done()
	data, err := readPreview(ctx, fs, path)
	if err != nil {
		return "", err
	}
	if isBinaryBytes(data) {
		return "[binary] " + http.DetectContentType(data), nil
	}
	return string(data), nil
}

func readPreview(ctx context.Context, src fileSource, path string) ([]byte, error) {
	if err := checkCanceled(ctx); err != nil {
		return nil, err
	}
	info, err := src.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !isSyncableRegularFile(info) {
		return nil, fmt.Errorf("cannot preview a %s", fileInfoKind(info))
	}
	if err := checkCanceled(ctx); err != nil {
		return nil, err
	}
	r, err := src.Open(path)
	if err != nil {
		return nil, err
	}
	stopWatching := closeOnCancel(ctx, r)
	defer func() {
		if stopWatching() {
			_ = r.Close()
		}
	}()

	content := make([]byte, previewLimit)
	n, err := io.ReadFull(r, content)
	if canceled := checkCanceled(ctx); canceled != nil {
		return nil, canceled
	}
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, err
	}
	content = content[:n]
	// A partial UTF-8 sequence at the byte limit is not binary data.
	if len(content) == previewLimit {
		last := len(content) - 1
		for last > 0 && !utf8.RuneStart(content[last]) {
			last--
		}
		if !utf8.FullRune(content[last:]) {
			content = content[:last]
		}
	}
	return content, nil
}

func isBinaryBytes(data []byte) bool {
	if !utf8.Valid(data) {
		return true
	}
	for _, value := range data {
		if value == 0 {
			return true
		}
	}
	return false
}
