package tunnel

import "time"

func (t *Tunnel) resetMetrics() {
	t.lastSample = time.Time{}
	t.uploadSpeed, t.downloadSpeed = 0, 0
	t.latency, t.latencyKnown = 0, false
}

func (t *Tunnel) refreshStats(now time.Time) {
	t.mu.RLock()
	if t.status != StatusRunning || t.conn == nil {
		t.mu.RUnlock()
		return
	}
	conn := t.conn
	generation := t.generation
	t.mu.RUnlock()

	latency := conn.Latency()
	up, down := conn.GetStats()

	t.mu.Lock()
	defer t.mu.Unlock()
	if t.deleted || t.generation != generation || t.conn != conn || t.status != StatusRunning {
		return
	}
	interval := now.Sub(t.lastSample)
	if interval <= 0 {
		return
	}
	t.lastSample = now
	if up < t.lastConnUpload {
		t.uploadBase = t.uploadBytes
		t.lastConnUpload = 0
	}
	if down < t.lastConnDownload {
		t.downloadBase = t.downloadBytes
		t.lastConnDownload = 0
	}
	deltaUp := up - t.lastConnUpload
	deltaDown := down - t.lastConnDownload
	t.uploadBytes = t.uploadBase + up
	t.downloadBytes = t.downloadBase + down
	t.uploadSpeed = max(0, int64(float64(deltaUp)*float64(time.Second)/float64(interval)))
	t.downloadSpeed = max(0, int64(float64(deltaDown)*float64(time.Second)/float64(interval)))
	t.lastConnUpload = up
	t.lastConnDownload = down
	t.latency = latency
	t.latencyKnown = latency > 0
}
