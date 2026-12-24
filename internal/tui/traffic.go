package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tunnel"
)

const trafficSamples = 120

func (l *tunnelList) sample() {
	items := l.controls.List()
	if l.history == nil {
		l.history = make(map[int][]int64, len(items))
	}
	for _, t := range items {
		sample := t.UploadSpeed + t.DownloadSpeed
		history := l.history[t.ID]
		if history == nil {
			history = make([]int64, 0, trafficSamples)
		}
		if len(history) == trafficSamples {
			copy(history, history[1:])
			history = history[:trafficSamples-1]
		}
		l.history[t.ID] = append(history, sample)
	}
	// Every active ID now has a history. Only build the lookup on removal.
	if len(l.history) == len(items) {
		return
	}
	seen := make(map[int]struct{}, len(items))
	for _, t := range items {
		seen[t.ID] = struct{}{}
	}
	for id := range l.history {
		if _, ok := seen[id]; !ok {
			delete(l.history, id)
		}
	}
}

func renderTunnelFlowLine(t tunnel.Snapshot, history []int64, width int) string {
	switch t.Status {
	case tunnel.StatusRunning, tunnel.StatusConnecting:
		return renderTrafficFlow(history, width)
	case tunnel.StatusError:
		return dangerStyle.Render(fitLine("flow paused  reconnect available", width))
	case tunnel.StatusStopped:
		return mutedStyle.Render(fitLine("flow stopped", width))
	default:
		return mutedStyle.Render(fitLine("flow unavailable", width))
	}
}

var trafficStyles = [...]lipgloss.Style{
	mutedStyle,
	lipgloss.NewStyle().Foreground(lipgloss.Color("#56616F")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")),
}

func renderTrafficFlow(history []int64, width int) string {
	width = max(20, width)
	if len(history) > width {
		history = history[len(history)-width:]
	}
	scale := int64(64 * 1024)
	for _, n := range history {
		scale = max(scale, n)
	}

	// Render each color run once. Idle histories are usually one run.
	var out, run strings.Builder
	run.WriteString(strings.Repeat("·", width-len(history)))
	current := 0
	for _, n := range history {
		symbol, tone := trafficBlock(n, scale)
		if tone != current {
			out.WriteString(trafficStyles[current].Render(run.String()))
			run.Reset()
			current = tone
		}
		run.WriteRune(symbol)
	}
	out.WriteString(trafficStyles[current].Render(run.String()))
	return out.String()
}

func trafficBlock(sample, scale int64) (rune, int) {
	if sample <= 0 {
		return '·', 0
	}
	blocks := [...]rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	level := int(float64(sample) * float64(len(blocks)-1) / float64(scale))
	tone := 0
	if level >= 5 {
		tone = 2
	} else if level >= 3 {
		tone = 1
	}
	return blocks[level], tone
}
