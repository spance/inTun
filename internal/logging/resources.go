package logging

import (
	"log/slog"
	"os"
	"runtime"
	"time"
)

// StartResourceLog is opt-in even when diagnostics are enabled. No listener,
// profiles or tunnel identifiers are needed to observe the running executable.
func StartResourceLog() func() {
	if os.Getenv(EnvLogPath) == "" || os.Getenv("INTUN_LOG_RESOURCES") != "1" {
		return func() {}
	}
	return sampleResources(Default(), 2*time.Second)
}

func sampleResources(logger *slog.Logger, interval time.Duration) func() {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				logger.Debug("resources", "goroutines", runtime.NumGoroutine())
			case <-stop:
				return
			}
		}
	}()
	return func() { close(stop); <-done }
}
