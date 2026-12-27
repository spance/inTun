package sftp

import "fmt"

// SkippedItem records one recoverable transfer failure.
type SkippedItem struct {
	Path   string
	Reason string
}

const maxSkippedDetails = 5

// TransferReport tracks committed files and all skips, retaining only a bounded
// sample of reasons.
type TransferReport struct {
	FilesCopied  int
	BytesCopied  int64
	Skipped      []SkippedItem
	SkippedCount int
}

// ExistingItem identifies one conflicting target shown during confirmation.
type ExistingItem struct {
	Path string
	Kind string
}

const maxExistingDetails = 5

// OverwriteReport counts all conflicts even when the displayed list is truncated.
type OverwriteReport struct {
	Items []ExistingItem
	Count int
}

func (r *TransferReport) addSkipped(path string, reason interface{}) {
	r.SkippedCount++
	if len(r.Skipped) >= maxSkippedDetails {
		return
	}

	reasonText := fmt.Sprint(reason)
	if reasonText == "" {
		reasonText = "skipped"
	}
	r.Skipped = append(r.Skipped, SkippedItem{
		Path:   path,
		Reason: reasonText,
	})
}

// HasSkipped uses the total rather than the bounded sample.
func (r TransferReport) HasSkipped() bool {
	return r.SkippedCount > 0
}

func (r *OverwriteReport) addExisting(path, kind string) {
	r.Count++
	if len(r.Items) >= maxExistingDetails {
		return
	}
	if kind == "" {
		kind = "existing target"
	}
	r.Items = append(r.Items, ExistingItem{
		Path: path,
		Kind: kind,
	})
}

// HasOverwrites indicates that explicit replacement approval is required.
func (r OverwriteReport) HasOverwrites() bool {
	return r.Count > 0
}
