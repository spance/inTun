package e2e

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
}

func TestSFTPDirectory(t *testing.T) {
	for _, remote := range []bool{false, true} {
		for _, action := range []string{"Cancel", "SkipSpecial", "LateDestination", "SourceChanged", "TargetChanged"} {
			t.Run(map[bool]string{false: "Upload", true: "Download"}[remote]+"/"+action, func(t *testing.T) {
				s := openSSH(t)
				d := direction(s, remote)
				src, dst := filepath.Join(d.source, "tree"), filepath.Join(d.destination, "tree")
				mkdir(t, filepath.Join(src, "sub"))
				mkdir(t, dst)
				old, fresh := []byte("old"), []byte("new")
				lab.Write(t, filepath.Join(src, "report"), fresh)
				lab.Write(t, filepath.Join(src, "sub", "child"), fresh)
				lab.Write(t, filepath.Join(dst, "report"), old)
				lab.Write(t, filepath.Join(dst, "only-here"), old)
				if action == "SkipSpecial" {
					specialFiles(t, src)
				}
				a := browser(t, s)
				a.SelectFirst(remote, "tree/")
				a.Send("r")
				a.Expect("Confirm Directory Sync", d.direction, "OVERWRITE: 1")
				assertFile(t, filepath.Join(dst, "report"), old)
				switch action {
				case "Cancel":
					a.Dismiss(terminal.Esc)
					absent(t, filepath.Join(dst, "sub"))
					assertFile(t, filepath.Join(dst, "report"), old)
				case "SkipSpecial":
					a.Expect("SKIP: 3")
					a.Send(terminal.Enter)
					a.Expect("SFTP "+d.verb+" with skips", d.direction, "Skipped 4 items", "OK")
					for _, name := range []string{"cycle", "alias", "broken", "denied"} {
						absent(t, filepath.Join(dst, name))
					}
					assertFile(t, filepath.Join(dst, "report"), fresh)
					assertFile(t, filepath.Join(dst, "sub", "child"), fresh)
				case "LateDestination":
					mkdir(t, filepath.Join(dst, "sub"))
					lab.Write(t, filepath.Join(dst, "sub", "child"), old)
					lab.Write(t, filepath.Join(src, "added-after-plan"), fresh)
					a.Send(terminal.Enter)
					a.Expect("SFTP "+d.verb+" with skips", d.direction, "Skipped 1 item", "OK")
					assertFile(t, filepath.Join(dst, "sub", "child"), old)
					absent(t, filepath.Join(dst, "added-after-plan"))
					assertFile(t, filepath.Join(dst, "report"), fresh)
				case "SourceChanged", "TargetChanged":
					path, want := filepath.Join(src, "report"), old
					if action == "TargetChanged" {
						path, want = filepath.Join(dst, "report"), []byte("alt")
					}
					// Keep the size unchanged; SFTP timestamps can be second-granularity.
					lab.Write(t, path, []byte("alt"))
					past := time.Now().Add(-time.Minute)
					if err := os.Chtimes(path, past, past); err != nil {
						t.Fatal(err)
					}
					a.Send(terminal.Enter)
					a.Expect("SFTP "+d.verb+" with skips", d.direction, "Skipped 1 item", "OK")
					assertFile(t, filepath.Join(dst, "report"), want)
					assertFile(t, filepath.Join(dst, "sub", "child"), fresh)
				}
				assertFile(t, filepath.Join(dst, "only-here"), old)
				noTemps(t, dst)
				if action != "Cancel" {
					a.Dismiss(terminal.Enter)
				}
				a.CloseFiles()
				a.QuitActive()
			})
		}
	}
}
