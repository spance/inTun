package tunnel

import "time"

type trafficMeter struct {
	total, last, rate int64
	pending           int64
}

// Transport counters are per connection and may reset independently.
func byteDelta(current, last int64) int64 {
	if current < last {
		return max(0, current)
	}
	return current - last
}

func (m *trafficMeter) sample(current int64, elapsed time.Duration) {
	delta := byteDelta(current, m.last)
	m.total += delta
	m.last = current
	// Counters are observable immediately. Keep their delta until there
	// is a nonzero time window in which to measure a rate.
	m.pending += delta
	if elapsed > 0 {
		m.rate = int64(float64(m.pending) / elapsed.Seconds())
		m.pending = 0
	}
}

func (t *Tunnel) resetMetrics() {
	t.lastSample = time.Time{}
	t.upload = trafficMeter{total: t.upload.total}
	t.download = trafficMeter{total: t.download.total}
	t.latency = 0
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
	if interval < 0 {
		return
	}
	t.lastSample = now
	t.upload.sample(up, interval)
	t.download.sample(down, interval)
	t.latency = latency
}
