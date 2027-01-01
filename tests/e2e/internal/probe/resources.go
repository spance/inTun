package probe

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Resources describes the CLI process, not the PTY harness or relay peer.
type Resources struct {
	RSSKiB, Handles, Goroutines int
	CPU                         time.Duration
}

// Read the first complete sample written after the last listener was removed.
func nextGoroutineCount(t *testing.T, log string) int {
	t.Helper()
	f, err := os.Open(log)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(f)
	var partial string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		line, err := reader.ReadString('\n')
		partial += line
		if errors.Is(err, io.EOF) {
			time.Sleep(200 * time.Millisecond)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, n, ok := strings.Cut(partial, "msg=resources goroutines="); ok {
			count, err := strconv.Atoi(strings.TrimSpace(n))
			if err != nil || count <= 0 {
				t.Fatalf("invalid goroutine sample: %q", n)
			}
			return count
		}
		partial = ""
	}
	t.Fatal("missing inTun resource sample")
	return 0
}

func Snapshot(t *testing.T, pid int, log string) Resources {
	t.Helper()
	var r Resources
	if log != "" {
		r.Goroutines = nextGoroutineCount(t, log)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	run := func(command string, args ...string) []byte {
		out, err := exec.CommandContext(ctx, command, args...).Output()
		if err != nil {
			t.Fatalf("sample child via %s: %v", command, err)
		}
		return out
	}
	id := strconv.Itoa(pid)
	if runtime.GOOS == "windows" {
		out := run("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
			"$p=Get-Process -Id "+id+"; [int64]($p.WorkingSet64/1KB); $p.HandleCount; [int64]$p.TotalProcessorTime.TotalMilliseconds")
		var ms int64
		if _, err := fmt.Sscan(string(out), &r.RSSKiB, &r.Handles, &ms); err != nil {
			t.Fatal(err)
		}
		r.CPU = time.Duration(ms) * time.Millisecond
	} else {
		var cpu string
		out := run("ps", "-p", id, "-o", "rss=,time=")
		if _, err := fmt.Sscan(string(out), &r.RSSKiB, &cpu); err != nil {
			t.Fatal(err)
		}
		// ps reports mm:ss.fraction on macOS and hh:mm:ss on Linux.
		for _, part := range strings.Split(cpu, ":") {
			n, err := time.ParseDuration(part + "s")
			if err != nil {
				t.Fatal(err)
			}
			r.CPU = 60*r.CPU + n
		}
		if runtime.GOOS == "linux" {
			entries, err := os.ReadDir("/proc/" + id + "/fd")
			if err != nil {
				t.Fatal(err)
			}
			r.Handles = len(entries)
		} else {
			for line := range bytes.Lines(run("lsof", "-nP", "-a", "-p", id, "-Ff")) {
				if len(line) > 1 && line[0] == 'f' && line[1] >= '0' && line[1] <= '9' {
					r.Handles++
				}
			}
		}
	}
	if r.RSSKiB <= 0 || r.Handles <= 0 {
		t.Fatalf("invalid process counters %+v", r)
	}
	return r
}
