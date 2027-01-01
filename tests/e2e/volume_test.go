package e2e

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func workload(t *testing.T, name string, fallback, limit int) int {
	t.Helper()
	if s := os.Getenv(name); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > limit {
			t.Fatalf("%s must be in [1,%d]", name, limit)
		}
		return n
	}
	return fallback
}

// Measure from confirmation to the acknowledged result, not just streamed
// payload. Change the source on each pass, then verify the installed file.
func measureFile(t *testing.T, remote bool) {
	s := openSSH(t)
	d := direction(s, remote)
	size := workload(t, "INTUN_E2E_FILE_MIB", 4, 128)
	data := bytes.Repeat([]byte("transfer"), size<<17)
	src := filepath.Join(d.source, "data.bin")
	dst := filepath.Join(d.destination, "data.bin")
	lab.Write(t, src, data)
	lab.Write(t, dst, []byte("before"))
	a := browser(t, s)
	a.SelectFirst(remote, "data.bin")
	times := make([]time.Duration, repetitions)
	for i := range times {
		data[len(data)-1] = byte(i)
		f, err := os.OpenFile(src, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.WriteAt(data[len(data)-1:], int64(len(data)-1))
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("prepare iteration: %v %v", err, closeErr)
		}
		a.Send("s")
		a.Expect("Confirm Overwrite", d.direction)
		start := time.Now()
		a.Send(terminal.Enter)
		a.ExpectWithin(2*time.Minute, "SFTP "+d.verb+" complete", "OK")
		times[i] = time.Since(start)
		assertFile(t, dst, data)
		noTemps(t, d.destination)
		a.Dismiss(terminal.Enter)
	}
	reportRate(t, d.verb, len(data), times)
	a.CloseFiles()
	a.QuitActive()
}

func TestSFTPVolume(t *testing.T) {
	if os.Getenv("INTUN_E2E_PERF") != "1" {
		t.Skip("opt in with INTUN_E2E_PERF=1")
	}
	count := workload(t, "INTUN_E2E_SMALL_FILES", 128, 10000)
	for _, remote := range []bool{false, true} {
		t.Run(map[bool]string{true: "Download", false: "Upload"}[remote], func(t *testing.T) {
			s := openSSH(t)
			d := direction(s, remote)
			name := func(dir string, n int) string {
				return filepath.Join(dir, "volume", strconv.Itoa(n%8), fmt.Sprintf("part-%05d", n))
			}
			body := func(n int) []byte { return bytes.Repeat([]byte(fmt.Sprintf("%08d", n)), 128) }
			for i := range count {
				if i < 8 {
					mkdir(t, filepath.Dir(name(d.source, i)))
				}
				lab.Write(t, name(d.source, i), body(i))
			}
			a := browser(t, s)
			a.SelectFirst(remote, "volume/")
			start := time.Now()
			a.Send("r")
			a.ExpectWithin(2*time.Minute, "Confirm Directory Sync", d.direction)
			planned := time.Now()
			a.Send(terminal.Enter)
			a.ExpectWithin(3*time.Minute, "SFTP "+d.verb+" complete", "OK")
			t.Logf("files=%d planning=%s execution=%s", count, planned.Sub(start).Round(time.Millisecond), time.Since(planned).Round(time.Millisecond))
			for i := range count {
				assertFile(t, name(d.destination, i), body(i))
			}
			noTemps(t, d.destination)
			a.Dismiss(terminal.Enter)
			a.CloseFiles()
			a.QuitActive()
		})
	}
}
