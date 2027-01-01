package probe

import (
	"testing"
	"time"
)

func TestCheckRetention(t *testing.T) {
	base := Resources{RSSKiB: 16000, Goroutines: 15, Handles: 10}
	limit := Resources{RSSKiB: 16000 + 32*1024, Goroutines: 19, Handles: 14, CPU: time.Hour}
	spike := Resources{RSSKiB: 200000, Goroutines: 50, Handles: 70}
	samples := []Resources{spike, base, base, base, spike, limit, limit, limit}
	if err := CheckRetention(samples); err != nil {
		t.Fatal(err)
	}
	// A fractional increase in the mean must not be truncated before checking.
	for _, c := range []struct {
		name string
		bump func(*Resources)
	}{
		{"RSS", func(r *Resources) { r.RSSKiB++ }},
		{"goroutines", func(r *Resources) { r.Goroutines++ }},
		{"handles", func(r *Resources) { r.Handles++ }},
	} {
		t.Run(c.name, func(t *testing.T) {
			last := limit
			c.bump(&last)
			samples[len(samples)-1] = last
			if err := CheckRetention(samples); err == nil {
				t.Fatal("missed excessive growth")
			}
		})
	}
	if CheckRetention(samples[:3]) == nil || CheckRetention(samples[:4]) != nil {
		t.Fatal("minimum sample count must include one warm-up cycle")
	}
}
