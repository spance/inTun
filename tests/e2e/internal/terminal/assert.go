package terminal

import (
	"strings"
	"time"
)

func (a *Terminal) Screen() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vt.String()
}

func (a *Terminal) Expect(parts ...string) string {
	a.t.Helper()
	return a.ExpectWithin(Timeout, parts...)
}

func (a *Terminal) ExpectWithin(timeout time.Duration, parts ...string) string {
	a.t.Helper()
	return a.until(timeout, strings.Join(parts, ", "), func(s string) bool {
		for _, p := range parts {
			if !strings.Contains(s, p) {
				return false
			}
		}
		return true
	})
}

// Until wakes on PTY output. Events may coalesce; always recheck the screen.
func (a *Terminal) Until(label string, match func(string) bool) string {
	a.t.Helper()
	return a.until(Timeout, label, match)
}

func (a *Terminal) until(timeout time.Duration, label string, match func(string) bool) string {
	a.t.Helper()
	a.record("expect " + label)
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		screen := a.Screen()
		if match(screen) {
			return screen
		}
		select {
		case <-a.changed:
		case <-a.done:
			a.t.Fatalf("unexpected exit (%v) waiting for %s", a.exitErr, label)
		case <-deadline.C:
			a.t.Fatalf("timed out waiting for %s", label)
		}
	}
}

// Forbid watches every subsequent screen update until the returned check runs.
// This catches transient states even when Until observes only a later frame.
func (a *Terminal) Forbid(text string) func() {
	a.t.Helper()
	a.mu.Lock()
	a.forbidden = text
	a.violation = strings.Contains(a.vt.String(), text)
	a.mu.Unlock()
	return func() {
		a.t.Helper()
		a.mu.Lock()
		defer a.mu.Unlock()
		a.forbidden = ""
		if a.violation {
			a.t.Fatal("a forbidden screen state appeared")
		}
	}
}
