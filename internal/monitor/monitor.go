package monitor

import (
	"context"
	"sync"
	"time"
)

const defaultMonitorInterval = time.Second

// Sampler reads cached counters; it must not block waiting for a network probe.
type Sampler interface {
	Sample(time.Time)
}

// Monitor drives a single sampling loop; it cannot be restarted after Stop.
type Monitor struct {
	manager   Sampler
	interval  time.Duration
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	startOnce sync.Once
}

// NewMonitor defaults to a one-second interval when interval is nonpositive.
func NewMonitor(manager Sampler, interval time.Duration) *Monitor {
	if interval <= 0 {
		interval = defaultMonitorInterval
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Monitor{
		manager:  manager,
		interval: interval,
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Start launches the loop once. Complete Start before calling Stop.
func (m *Monitor) Start() {
	m.startOnce.Do(func() {
		m.wg.Add(1)
		go m.run()
	})
}

// Stop cancels the loop and waits for the active sample to finish.
func (m *Monitor) Stop() {
	m.cancel()
	m.wg.Wait()
}

func (m *Monitor) run() {
	defer m.wg.Done()

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.manager.Sample(time.Now())
		}
	}
}
