package e2e

import (
	"os"
	"path/filepath"
	"testing"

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
		for _, action := range []string{"Cancel", "SkipSpecial", "LateDestination", "SourceChanged"} {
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
					for link, path := range map[string]string{"cycle": ".", "alias": "report", "broken": "missing"} {
						if err := os.Symlink(path, filepath.Join(src, link)); err != nil {
							t.Fatal(err)
						}
					}
					if err := os.WriteFile(filepath.Join(src, "denied"), old, 0000); err != nil {
						t.Fatal(err)
					}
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
					a.Expect("finished with skips", "Skipped 4 item", "OK")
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
					a.Expect("finished with skips", "Skipped 1 item", "OK")
					assertFile(t, filepath.Join(dst, "sub", "child"), old)
					absent(t, filepath.Join(dst, "added-after-plan"))
					assertFile(t, filepath.Join(dst, "report"), fresh)
				case "SourceChanged":
					lab.Write(t, filepath.Join(src, "report"), []byte("changed after approval"))
					a.Send(terminal.Enter)
					a.Expect("finished with skips", "Skipped 1 item", "OK")
					assertFile(t, filepath.Join(dst, "report"), old)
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
