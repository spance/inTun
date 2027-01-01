package e2e

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

const marker = "zz-fixture-root"

type transfer struct {
	source, destination string
	verb, direction     string
}

func direction(s *lab.Endpoint, remote bool) transfer {
	if remote {
		return transfer{s.Remote, s.Local, "download", "REMOTE -> LOCAL"}
	}
	return transfer{s.Local, s.Remote, "upload", "LOCAL -> REMOTE"}
}

func browser(t *testing.T, s *lab.Endpoint) pages.App {
	t.Helper()
	lab.Write(t, filepath.Join(s.Remote, marker), nil)
	a := pages.App{Terminal: s.Start(t)}
	a.Map(pages.LocalTCP, probe.Address(t, "tcp"), "127.0.0.1:80")
	a.Expect("Running")
	a.OpenFiles(marker)
	return a
}

func assertFile(t *testing.T, path string, want []byte) {
	t.Helper()
	if got := read(t, path); !bytes.Equal(got, want) {
		t.Fatalf("unexpected %s contents (%d vs %d bytes)", filepath.Base(path), len(got), len(want))
	}
}

func absent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("unexpected entry %s: %v", filepath.Base(path), err)
	}
}

func noTemps(t *testing.T, dir string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(entry.Name(), ".intun-") {
			t.Errorf("staging file left behind in %s", filepath.Base(dir))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSFTPFile(t *testing.T) {
	for _, remote := range []bool{false, true} {
		for _, action := range []string{"New", "Cancel", "Overwrite", "Appeared", "Changed"} {
			t.Run(map[bool]string{false: "Upload", true: "Download"}[remote]+"/"+action, func(t *testing.T) {
				s := openSSH(t)
				d := direction(s, remote)
				const name = "report.txt"
				src, dst := filepath.Join(d.source, name), filepath.Join(d.destination, name)
				data, old := bytes.Repeat([]byte("transfer-data\n"), 4096), []byte("original")
				lab.Write(t, src, data)
				if action == "Cancel" || action == "Overwrite" || action == "Changed" {
					lab.Write(t, dst, old)
				}
				a := browser(t, s)
				a.SelectFirst(remote, name)
				if action == "Appeared" {
					lab.Write(t, dst, old)
				}
				a.Send("s")
				if action != "New" {
					a.Expect("Confirm Overwrite", d.direction, "SOURCE", "DESTINATION", "OVERWRITE: 1")
					assertFile(t, dst, old)
					if action == "Changed" {
						newer := []byte("another writer updated this file")
						lab.Write(t, dst, newer)
						a.Send(terminal.Enter)
						a.Expect("SFTP "+d.verb+" failed", "destination changed", "OK")
						a.Dismiss(terminal.Enter)
						assertFile(t, dst, newer)
					} else if action == "Cancel" {
						a.Dismiss(terminal.Esc)
						assertFile(t, dst, old)
					} else {
						a.Send(terminal.Enter)
					}
				}
				if action != "Cancel" && action != "Changed" {
					a.Expect("SFTP "+d.verb+" complete", d.direction, "Copied  1 file", "OK")
					a.Dismiss(terminal.Enter)
					assertFile(t, dst, data)
				}
				assertFile(t, src, data)
				checkFileMode(t, dst)
				noTemps(t, d.destination)
				a.CloseFiles()
				a.QuitActive()
			})
		}
	}
}
