package e2e

import (
	"bytes"
	wire "encoding/binary"
	"io"
	"net"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
)

// These are repeatable measurements, not absolute throughput thresholds on
// shared CI hosts. Every timed exchange also checks the bytes received.
func TestPerformance(t *testing.T) {
	if os.Getenv("INTUN_E2E_PERF") != "1" {
		t.Skip("opt in with INTUN_E2E_PERF=1")
	}
	t.Log(runtime.GOOS, runtime.GOARCH, runtime.Version())
	t.Run("TCP", measureTCP)
	t.Run("UDP", measureUDP)
	t.Run("Upload", func(t *testing.T) { measureFile(t, false) })
	t.Run("Download", func(t *testing.T) { measureFile(t, true) })
}

const repetitions = 5

func reportRate(t *testing.T, label string, size int, times []time.Duration) {
	t.Helper()
	slices.Sort(times)
	median := times[len(times)/2]
	t.Logf("%s bytes=%d median=%s goodput=%.2f MiB/s", label, size, median.Round(time.Microsecond), float64(size)/(1<<20)/median.Seconds())
}

func measureTCP(t *testing.T) {
	s := openSSH(t)
	a := pages.App{Terminal: s.Start(t)}
	listen := probe.Address(t, "tcp")
	target, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	a.Map(pages.LocalTCP, listen, target.Addr().String())
	a.Expect("Running", "RTT")
	before := probe.Snapshot(t, a.PID(), "")
	time.Sleep(5 * time.Second)
	idle := probe.Snapshot(t, a.PID(), "")
	t.Logf("idle five seconds: cpu=%s rss_kib=%d", idle.CPU-before.CPU, idle.RSSKiB)

	payload := bytes.Repeat([]byte("tunnel01"), 1<<20)
	got := make([]byte, len(payload))
	for i, addr := range []string{target.Addr().String(), listen} {
		c, err := net.DialTimeout("tcp4", addr, 3*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = target.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second))
		peer, err := target.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer peer.Close()
		times := make([]time.Duration, repetitions)
		for n := range times {
			wire.BigEndian.PutUint32(payload, uint32(n+1))
			deadline := time.Now().Add(15 * time.Second)
			_ = c.SetDeadline(deadline)
			_ = peer.SetDeadline(deadline)
			done := make(chan error, 1)
			start := time.Now()
			go func() { _, err := io.Copy(c, bytes.NewReader(payload)); done <- err }()
			_, readErr := io.ReadFull(peer, got)
			writeErr := <-done
			times[n] = time.Since(start)
			if readErr != nil || writeErr != nil || !bytes.Equal(payload, got) {
				t.Fatalf("TCP transfer failed: read=%v write=%v", readErr, writeErr)
			}
		}
		reportRate(t, []string{"direct", "tunnel"}[i], len(payload), times)
	}
	active := probe.Snapshot(t, a.PID(), "")
	t.Logf("transfer window: cpu=%s rss_kib=%d", active.CPU-idle.CPU, active.RSSKiB)
	a.QuitActive()
}

func measureUDP(t *testing.T) {
	s := relayFixture(t, lab.RelayHost{})
	a := pages.App{Terminal: s.Start(t)}
	listen, echo := probe.Address(t, "udp"), probe.UDPServer(t)
	a.Map(pages.LocalUDP, listen, echo.Addr)
	a.Expect("Running", "RTT")
	for i, addr := range []string{echo.Addr, listen} {
		c, err := net.Dial("udp4", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		const packets = 256
		data, buf := make([]byte, 1200), make([]byte, 1201)
		times := make([]time.Duration, repetitions)
		rtt := make([]time.Duration, 0, repetitions*packets)
		for n := range times {
			_ = c.SetDeadline(time.Now().Add(10 * time.Second))
			start := time.Now()
			for seq := range packets {
				wire.BigEndian.PutUint32(data, uint32(n*packets+seq))
				stamp := time.Now()
				if _, err := c.Write(data); err != nil {
					t.Fatal(err)
				}
				size, err := c.Read(buf)
				rtt = append(rtt, time.Since(stamp))
				if err != nil || !bytes.Equal(data, buf[:size]) {
					t.Fatalf("UDP echo %d: %v", seq, err)
				}
			}
			times[n] = time.Since(start)
		}
		label := []string{"direct", "tunnel"}[i]
		reportRate(t, label, packets*len(data), times)
		slices.Sort(rtt)
		t.Logf("%s RTT p50=%s p95=%s", label, rtt[len(rtt)/2], rtt[95*len(rtt)/100])
	}
	a.QuitActive()
}
