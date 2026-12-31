package e2e

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func TestSFTPBrowser(t *testing.T) {
	for _, remote := range []bool{false, true} {
		for _, action := range []string{"Preview", "Binary", "Rename", "Conflict", "InvalidName", "Navigation"} {
			t.Run(map[bool]string{false: "Local", true: "Remote"}[remote]+"/"+action, func(t *testing.T) {
				s := openSSH(t)
				dir := direction(s, remote).source
				name := "example.txt"
				src := filepath.Join(dir, name)
				content := []byte("unique preview text")
				if action == "Binary" {
					content = []byte{0, 1, 2, 255}
				}
				if action == "Conflict" {
					lab.Write(t, filepath.Join(dir, "z.txt"), []byte("keep"))
				}
				if action == "Navigation" {
					mkdir(t, src)
					for i := range 36 {
						lab.Write(t, filepath.Join(src, fmt.Sprintf("row-%02d", i)), nil)
					}
				} else {
					lab.Write(t, src, content)
				}
				a := browser(t, s)
				a.SelectFirst(remote, name)
				switch action {
				case "Preview", "Binary":
					a.Send("v")
					if action == "Preview" {
						a.Expect("Preview", "unique preview text")
					} else {
						a.Expect("Preview", "[binary")
					}
					a.Send(terminal.Esc)
					a.Until("preview closed", func(screen string) bool {
						return strings.Contains(screen, "Rename") && !strings.Contains(screen, "Close Preview")
					})
				case "Rename":
					a.Rename("new.txt")
					a.Expect("› new.txt", "selected")
					assertFile(t, filepath.Join(dir, "new.txt"), content)
					absent(t, src)
				case "Conflict", "InvalidName":
					if action == "Conflict" {
						a.Rename("z.txt")
					} else {
						a.Rename("../outside")
					}
					a.Expect("Rename failed")
					assertFile(t, src, content)
					if action == "Conflict" {
						assertFile(t, filepath.Join(dir, "z.txt"), []byte("keep"))
					}
					absent(t, filepath.Join(dir, "..", "outside"))
				case "Navigation":
					a.Send(terminal.Enter)
					a.Expect("row-00", "36 items")
					a.Resize(72, 14)
					a.Expect("SFTP", "row-00", "Close")
					a.Send(terminal.End)
					a.Expect("› row-35", "Close")
					a.Send(terminal.Home + "\x7f")
					a.Expect("› " + name + "/")
				}
				a.CloseFiles()
				a.QuitActive()
			})
		}
	}
}
