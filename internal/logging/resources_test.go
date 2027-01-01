package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestResourceSamplerStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))
		stop := sampleResources(logger, time.Second)
		synctest.Wait()
		time.Sleep(2500 * time.Millisecond)
		stop()
		time.Sleep(2 * time.Second)
		if strings.Count(out.String(), "goroutines=") != 2 {
			t.Fatal(out.String())
		}
	})
}
