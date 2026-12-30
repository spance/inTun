package platform

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type activityStream struct{ net.Conn }

func (activityStream) Read(b []byte) (int, error)  { return copy(b, "reply"), nil }
func (activityStream) Write(b []byte) (int, error) { return len(b), nil }

func TestSSHProbeSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		activity := newSSHActivity()
		conn := &observedSSHConn{Conn: activityStream{}, activity: activity}
		write := func() { _, _ = conn.Write([]byte("request")) }
		reply := func() { _, _ = conn.Read(make([]byte, 5)) }
		var calls atomic.Int32
		go activity.watch(ctx, func() error {
			write()
			reply()
			calls.Add(1)
			return nil
		})
		start := time.Now()
		advance := func(dt time.Duration, want int32) {
			t.Helper()
			time.Sleep(dt)
			synctest.Wait()
			if n := calls.Load(); n != want {
				t.Fatalf("at %s: %d probes, want %d", time.Since(start), n, want)
			}
		}

		advance(0, 1) // Initial RTT, then no idle probe for 30 seconds.
		advance(29*time.Second, 1)
		advance(time.Second, 2)
		write()
		advance(750*time.Millisecond, 2)
		reply()
		advance(time.Second, 2) // Brief stalls do not need a probe.

		write()
		advance(500*time.Millisecond, 2)
		write()
		advance(500*time.Millisecond, 3) // Extra writes cannot postpone it.
		for range 14 {
			write()
			advance(time.Second, 3)
		}
		advance(time.Second, 4) // A healthy one-way stream is rate limited.
		advance(29*time.Second, 4)
		advance(time.Second, 5)
	})
}
