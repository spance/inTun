package sftp

import "sync"

// ProgressInfo shares writer updates with the terminal through Snapshot.
type ProgressInfo struct {
	mu    sync.RWMutex
	state ProgressSnapshot
}

// ProgressSnapshot holds a consistent set of transfer counters for one render.
type ProgressSnapshot struct {
	Done   int64
	Total  int64
	File   string
	Speed  int64
	Active bool
}

// NewProgressInfo starts progress tracking for a planned byte count.
func NewProgressInfo(file string, total int64) *ProgressInfo {
	return &ProgressInfo{state: ProgressSnapshot{File: file, Total: total, Active: true}}
}

// Update records cumulative bytes and the current file.
func (p *ProgressInfo) Update(done, total int64, file string) {
	p.mu.Lock()
	p.state.Done = done
	p.state.Total = total
	p.state.File = file
	p.mu.Unlock()
}

// SetSpeed records the sampled transfer rate in bytes per second.
func (p *ProgressInfo) SetSpeed(speed int64) {
	p.mu.Lock()
	p.state.Speed = speed
	p.mu.Unlock()
}

// SetActive changes the running flag without discarding final counters.
func (p *ProgressInfo) SetActive(active bool) {
	p.mu.Lock()
	p.state.Active = active
	p.mu.Unlock()
}

// Snapshot reads all progress fields under one lock.
func (p *ProgressInfo) Snapshot() ProgressSnapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.state
}
