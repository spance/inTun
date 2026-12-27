package sftp

import (
	"context"
	"os"
)

// ReadRemoteDir lists one remote directory without following its child links.
func (s *Client) ReadRemoteDir(ctx context.Context, path string) ([]FileEntry, error) {
	fs, done, err := s.beginOperation(ctx)
	if err != nil {
		return nil, err
	}
	defer done()

	infos, err := fs.ReadDirContext(ctx, path)
	if err != nil {
		return nil, err
	}

	entries := make([]FileEntry, 0, len(infos))
	for _, info := range infos {
		entries = append(entries, fileEntryFromInfo(info))
	}
	sortEntries(entries)
	return entries, nil
}

// ReadLocalDir lists a local directory using the browser's ordering rules.
func ReadLocalDir(path string) ([]FileEntry, error) {
	infos, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	entries := make([]FileEntry, 0, len(infos))
	for _, entry := range infos {
		if info, err := entry.Info(); err == nil {
			entries = append(entries, fileEntryFromInfo(info))
		} else {
			// Keep the listing usable if metadata becomes inaccessible.
			entries = append(entries, FileEntry{Name: entry.Name(), Mode: entry.Type(), IsDir: entry.IsDir()})
		}
	}
	sortEntries(entries)
	return entries, nil
}
