package sftp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

// SyncDirection determines which filesystem owns Source and which owns Target.
type SyncDirection int

const (
	SyncUpload SyncDirection = iota
	SyncDownload
)

// SyncRequest names exact paths, not an implicit destination directory.
type SyncRequest struct {
	Direction      SyncDirection
	Source, Target string
	Recursive      bool
}

// SyncPlan holds a private, immutable manifest. Confirmation applies only to
// the exact entries observed by this client during this preflight.
type SyncPlan struct {
	manifest  *manifest
	confirmed bool
}

// PlanSummary is a detached description of the planned work, not an execution token.
type PlanSummary struct {
	SyncRequest
	TotalBytes int64
	Overwrites OverwriteReport
	Preflight  TransferReport
}

type manifest struct {
	owner   *Client
	summary PlanSummary
	entries []syncEntry
}

type syncEntry struct {
	source, target string
	planned        fileStamp
	approved       *fileStamp
	end            int // Exclusive end of a directory subtree in preorder. Zero for files.
}

// Lstat supplies the same fields locally and over SFTP. Matching metadata
// detects common edits, not content identity or an atomic compare-and-swap.
type fileStamp struct {
	size     int64
	modified time.Time
	mode     os.FileMode
}

func stamp(info os.FileInfo) fileStamp {
	return fileStamp{size: info.Size(), modified: info.ModTime(), mode: info.Mode().Perm()}
}

func (s fileStamp) matches(info os.FileInfo) bool {
	return info != nil && info.Size() == s.size && info.Mode().Perm() == s.mode && info.ModTime().Equal(s.modified)
}

func (e syncEntry) isDir() bool { return e.end != 0 }

// Summary copies the bounded detail lists so callers cannot edit the manifest.
func (p SyncPlan) Summary() PlanSummary {
	if p.manifest == nil {
		return PlanSummary{}
	}
	s := p.manifest.summary
	s.Overwrites.Items = slices.Clone(s.Overwrites.Items)
	s.Preflight.Skipped = slices.Clone(s.Preflight.Skipped)
	return s
}

// NeedsConfirmation is true for unapproved recursive scans and overwrites.
func (p SyncPlan) NeedsConfirmation() bool {
	return p.manifest != nil && !p.confirmed && (p.manifest.summary.Recursive || p.manifest.summary.Overwrites.HasOverwrites())
}

// Confirmed returns an approved copy of this plan, never permission to rescan.
func (p SyncPlan) Confirmed() SyncPlan {
	p.confirmed = true
	return p
}

// Plan captures a session-bound manifest without writing to the destination.
func (s *Client) Plan(ctx context.Context, request SyncRequest) (SyncPlan, error) {
	if err := checkCanceled(ctx); err != nil {
		return SyncPlan{}, err
	}
	if s == nil {
		return SyncPlan{}, errors.New("SFTP client is not connected")
	}
	if request.Source == "" || request.Target == "" || (request.Direction != SyncUpload && request.Direction != SyncDownload) {
		return SyncPlan{}, errors.New("invalid sync request")
	}
	fs, done, err := s.beginOperation(ctx)
	if err != nil {
		return SyncPlan{}, err
	}
	defer done()
	m := &manifest{owner: s, summary: PlanSummary{SyncRequest: request}}
	src, dst := syncEndpoints(fs, request.Direction)
	scanner := syncScanner{manifest: m, src: src, dst: dst}
	if err := scanner.scan(ctx, request.Source, request.Target, true); err != nil {
		return SyncPlan{}, err
	}
	if err := checkCanceled(ctx); err != nil {
		return SyncPlan{}, err
	}
	return SyncPlan{manifest: m}, nil
}

type syncScanner struct {
	*manifest
	src, dst syncEndpoint
}

func (m *syncScanner) skip(ctx context.Context, source string, err error) error {
	if fatal := m.owner.transferFailure(ctx, err); fatal != nil {
		return fatal
	}
	if !m.summary.Recursive {
		return err
	}
	m.summary.Preflight.addSkipped(source, err)
	return nil
}

func (m *syncScanner) scan(ctx context.Context, source, target string, parentExists bool) error {
	if err := checkCanceled(ctx); err != nil {
		return err
	}
	info, err := m.src.Lstat(source)
	if err != nil {
		if os.IsNotExist(err) && !m.summary.Recursive {
			return errors.New("source no longer exists")
		}
		return m.skip(ctx, source, fmt.Errorf("inspect source: %w", err))
	}
	if source == m.summary.Source && m.summary.Recursive && !info.IsDir() {
		return errors.New("source is no longer a directory")
	}
	if !isSyncableRegularFile(info) && !(info.IsDir() && m.summary.Recursive) {
		return m.skip(ctx, source, fmt.Errorf("skipped non-regular file: %s", fileInfoKind(info)))
	}
	// A new destination subtree cannot contain any approved overwrites.
	// Execution still checks each path, including files that appeared later.
	var existing os.FileInfo
	if parentExists {
		existing, err = m.inspectTarget(target, info.IsDir())
		if err != nil {
			return m.skip(ctx, source, err)
		}
	}

	entry := syncEntry{source: source, target: target}
	if !info.IsDir() {
		entry.planned = stamp(info)
		if existing != nil {
			approved := stamp(existing)
			entry.approved = &approved
			m.summary.Overwrites.addExisting(target, "file")
		}
		m.summary.TotalBytes += entry.planned.size
		m.entries = append(m.entries, entry)
		return nil
	}

	names, err := m.src.names(ctx, source)
	if err != nil {
		return m.skip(ctx, source, fmt.Errorf("read directory: %w", err))
	}
	// The listing already bounds the immediate children. Reserve their slots
	// together so a large flat tree does not repeatedly copy the manifest.
	m.entries = slices.Grow(m.entries, len(names)+1)
	index := len(m.entries)
	m.entries = append(m.entries, entry)
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if name == "." || name == ".." {
			continue
		}
		if !ValidEntryName(name) {
			m.summary.Preflight.addSkipped(source, "invalid child name")
			continue
		}
		if _, duplicate := seen[name]; duplicate {
			continue
		}
		seen[name] = struct{}{}
		if err := m.scan(ctx, m.src.join(source, name), m.dst.join(target, name), existing != nil); err != nil {
			return err
		}
	}
	m.entries[index].end = len(m.entries)
	return nil
}

func (m *syncScanner) inspectTarget(target string, directory bool) (os.FileInfo, error) {
	info, err := m.dst.Lstat(target)
	switch {
	case os.IsNotExist(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("inspect destination %s: %w", target, err)
	case directory && info.IsDir(), !directory && isSyncableRegularFile(info):
		return info, nil
	default:
		return nil, fmt.Errorf("target exists as %s", fileInfoKind(info))
	}
}
