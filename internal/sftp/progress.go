package sftp

import "sync"

type ProgressInfo struct {
	mu    sync.RWMutex
	state ProgressSnapshot
}

type ProgressSnapshot struct {
	Done   int64
	Total  int64
	File   string
	Speed  int64
	Active bool
}

func NewProgressInfo(file string, total int64) *ProgressInfo {
	return &ProgressInfo{state: ProgressSnapshot{File: file, Total: total, Active: true}}
}

func (p *ProgressInfo) Update(done, total int64, file string) {
	p.mu.Lock()
	p.state.Done = done
	p.state.Total = total
	p.state.File = file
	p.mu.Unlock()
}

func (p *ProgressInfo) SetSpeed(speed int64) {
	p.mu.Lock()
	p.state.Speed = speed
	p.mu.Unlock()
}

func (p *ProgressInfo) SetActive(active bool) {
	p.mu.Lock()
	p.state.Active = active
	p.mu.Unlock()
}

func (p *ProgressInfo) Snapshot() ProgressSnapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.state
}
