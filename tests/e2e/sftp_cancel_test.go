package e2e

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func TestSFTPCancel(t *testing.T) {
	for _, remote := range []bool{false, true} {
		for _, fault := range []string{"Cancel", "Disconnect", "Kill"} {
			t.Run(map[bool]string{false: "Upload", true: "Download"}[remote]+"/"+fault, func(t *testing.T) {
				s := openSSH(t)
				link := s.Intercept(t, remote)
				defer link.Resume()
				d := direction(s, remote)
				dst := filepath.Join(d.destination, "copy.txt")
				lab.Write(t, filepath.Join(d.source, "copy.txt"), bytes.Repeat([]byte("data"), 65536))
				original := []byte("preserve")
				lab.Write(t, dst, original)
				a := browser(t, s)
				a.SelectFirst(remote, "copy.txt")
				a.Send("s")
				a.Expect("Confirm Overwrite")
				link.Arm()
				a.Send(terminal.Enter)
				link.Wait(t)
				a.Expect("Transferring")
				staged := func() bool {
					files, err := filepath.Glob(filepath.Join(d.destination, ".intun-*"))
					if err != nil {
						t.Fatal(err)
					}
					return len(files) > 0
				}
				if !staged() {
					t.Fatal("did not reach the staging phase")
				}
				assertFile(t, dst, original)
				if fault != "Cancel" {
					if fault == "Kill" {
						a.Kill()
						link.Resume()
					} else {
						s.Drop()
						link.Resume()
						a.Expect("SFTP "+d.verb+" failed", "OK")
						a.Dismiss(terminal.Enter)
						a.Send("q")
						a.Expect("TUNNELS", "Error")
						a.Quit()
					}
					sessions(t, s, 0)
					assertFile(t, dst, original)
					if remote && fault == "Disconnect" {
						noTemps(t, d.destination)
					} else if staged() {
						t.Log("uncommitted staging file remains in isolated workspace after hard loss")
					}
					return
				}
				a.CloseFiles()
				link.Resume()
				probe.Eventually(t, func() error {
					if staged() {
						return errors.New("cancelling a live transfer left staging data behind")
					}
					return nil
				})
				assertFile(t, dst, original)
				a.OpenFiles(marker)
				a.CloseFiles()
				a.QuitActive()
			})
		}
	}
}
