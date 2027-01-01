package probe

import "fmt"

// CheckRetention compares disjoint post-cleanup windows. Ignore startup
// allocations and noise in the middle of the run. CPU time is cumulative.
func CheckRetention(samples []Resources) error {
	if len(samples) < 4 {
		return fmt.Errorf("need at least four cleanup samples, got %d", len(samples))
	}
	n := min(3, (len(samples)-1)/2)
	var rss, goroutines, handles int
	for i, tail := range samples[len(samples)-n:] {
		base := samples[1+i]
		rss += tail.RSSKiB - base.RSSKiB
		goroutines += tail.Goroutines - base.Goroutines
		handles += tail.Handles - base.Handles
	}
	if rss > 32*1024*n || goroutines > 4*n || handles > 4*n {
		mean := func(sum int) float64 { return float64(sum) / float64(n) }
		return fmt.Errorf("post-cleanup growth: RSS %+.1f KiB, goroutines %+.1f, handles %+.1f",
			mean(rss), mean(goroutines), mean(handles))
	}
	return nil
}
