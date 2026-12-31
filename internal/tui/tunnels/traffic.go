package tunnels

import (
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/spance/intun/internal/tui/components"
	"github.com/spance/intun/internal/tui/theme"
	"github.com/spance/intun/internal/tunnel"
)

const trafficSamples = 120

// Sample records bounded traffic history and drops removed tunnels.
func (l *List) Sample() {
	items := l.controls.List()
	if l.history == nil {
		l.history = make(map[int][]int64, len(items))
	}
	for _, t := range items {
		sample := int64(-1) // No measurement, distinct from an idle running tunnel.
		if t.Status == tunnel.StatusRunning {
			sample = t.UploadSpeed + t.DownloadSpeed
		}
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
	case tunnel.StatusRunning:
		return renderTrafficFlow(history, width)
	case tunnel.StatusConnecting:
		var elapsed time.Duration
		if !t.AttemptAt.IsZero() {
			elapsed = max(0, time.Since(t.AttemptAt))
		}
		return components.TruncateANSI(connectingLine(elapsed), width)
	case tunnel.StatusError:
		return theme.DangerStyle.Render(components.FitLine("flow paused  reconnect available", width))
	case tunnel.StatusStopped:
		return theme.MutedStyle.Render("Transfer paused")
	default:
		return theme.MutedStyle.Render(components.FitLine("flow unavailable", width))
	}
}

func connectingLine(elapsed time.Duration) string {
	frames := spinner.MiniDot.Frames
	frame := frames[elapsed/(500*time.Millisecond)%time.Duration(len(frames))]
	return theme.WarningStyle.Render(frame) + theme.MutedStyle.Render(fmt.Sprintf("  %ds elapsed", elapsed/time.Second))
}

var trafficStyles = [...]lipgloss.Style{
	theme.LineStyle,
	lipgloss.NewStyle().Foreground(theme.ColorFlowLow),
	lipgloss.NewStyle().Foreground(theme.ColorFlowMid),
	theme.MutedStyle,
}

func renderTrafficFlow(history []int64, width int) string {
	width = max(20, width)
	slots := min(width, trafficSamples)
	history = history[max(0, len(history)-slots):]
	scale := int64(64)
	for _, n := range history {
		scale = max(scale, n)
	}

	// Render each color run once. Idle histories are usually one run.
	var out, run strings.Builder
	// Above 120 columns widen samples instead of implying a longer time span.
	start := slots - len(history)
	run.WriteString(strings.Repeat(" ", start*width/slots))
	current := 0
	for i, n := range history {
		symbol, tone := trafficBlock(n, scale)
		if tone != current {
			out.WriteString(trafficStyles[current].Render(run.String()))
			run.Reset()
			current = tone
		}
		for range (start+i+1)*width/slots - (start+i)*width/slots {
			run.WriteRune(symbol)
		}
	}
	out.WriteString(trafficStyles[current].Render(run.String()))
	return out.String()
}

func trafficBlock(sample, scale int64) (rune, int) {
	if sample < 0 {
		return ' ', 0
	}
	if sample == 0 {
		return '·', 0
	}
	blocks := [...]rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	// A square-root scale keeps small bursts visible alongside large transfers.
	level := int(math.Sqrt(float64(sample)/float64(scale)) * float64(len(blocks)-1))
	tone := 1
	if level >= 5 {
		tone = 3
	} else if level >= 3 {
		tone = 2
	}
	return blocks[level], tone
}
