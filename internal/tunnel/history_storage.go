package tunnel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/spance/intun/internal/logging"
)

var historyLog = logging.Default().With("component", "tunnel_history")

const maxHistoryEntryBytes = 16 << 10

// Each mode has its own file so separate instances can update different presets independently.
func (e historyEntry) filename() string {
	return e.Profile + "-" + e.Forward.Type.String() + "-" + e.Forward.Protocol.String() + ".json"
}

func (h *History) load() {
	files, err := os.ReadDir(h.dir)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		historyLog.Warn("load tunnel history", "error", err)
		return
	}
	invalid := 0
	for _, file := range files {
		if !file.Type().IsRegular() || !strings.HasSuffix(file.Name(), ".json") {
			continue
		}
		entry, ok := readHistoryEntry(h.dir, file)
		if !ok {
			invalid++
			continue
		}
		h.setEntry(entry)
	}
	if invalid > 0 {
		historyLog.Warn("skipped unreadable tunnel history entries", "count", invalid)
	}
}

func readHistoryEntry(dir string, file os.DirEntry) (historyEntry, bool) {
	var entry historyEntry
	info, err := file.Info()
	if err != nil || info.Size() > maxHistoryEntryBytes {
		return entry, false
	}
	data, err := os.ReadFile(filepath.Join(dir, file.Name()))
	if err != nil || json.Unmarshal(data, &entry) != nil {
		return entry, false
	}
	profile, err := hex.DecodeString(entry.Profile)
	valid := err == nil && len(profile) == sha256.Size && !entry.ConnectedAt.IsZero() &&
		entry.Forward.Validate() == nil && entry.filename() == file.Name()
	return entry, valid
}

func (h *History) writeLoop() {
	defer close(h.done)
	for range h.wake {
		h.mu.Lock()
		pending := h.pending
		h.pending = make(map[string]historyEntry)
		h.mu.Unlock()

		if err := os.MkdirAll(h.dir, 0700); err != nil {
			historyLog.Warn("create tunnel history directory", "error", err)
			continue
		}
		for filename, entry := range pending {
			if err := writeHistoryEntry(h.dir, filename, entry); err != nil {
				historyLog.Warn("save tunnel history entry", "error", err)
			}
		}
	}
}

func writeHistoryEntry(dir, filename string, entry historyEntry) error {
	file, err := os.CreateTemp(dir, ".tunnel-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := json.NewEncoder(file).Encode(entry); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, filename))
}
