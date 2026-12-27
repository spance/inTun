package e2e

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/terminal"
	"golang.org/x/sys/windows"
)

func specialFiles(t *testing.T, dir string) {
	t.Helper()
	for link, target := range map[string]string{"cycle": ".", "alias": "report", "broken": "missing"} {
		err := os.Symlink(target, filepath.Join(dir, link))
		if errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) {
			// Directory junctions require no symlink privilege. The only cmd
			// arguments are fixed fixture names, never a caller-supplied path.
			if target == "report" {
				target = "sub"
			}
			cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"),
				"/d", "/c", "mklink", "/J", link, target)
			cmd.Dir = dir
			err = cmd.Run()
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	// Mode 0000 on Windows does not deny reads. Lock a byte so the
	// manifest can stat the file but a real ReadFile cannot copy it.
	file, err := os.Create(filepath.Join(dir, "denied"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	if _, err := file.WriteString("old"); err != nil {
		t.Fatal(err)
	}
	if err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0, &windows.Overlapped{}); err != nil {
		t.Fatal(err)
	}
}

func checkFileMode(t *testing.T, dst string) {
	t.Helper()
	info, err := os.Stat(dst)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0200 == 0 {
		t.Fatal("expected a writable regular file")
	}
}

func TestWindowsLockedDestination(t *testing.T) {
	s := openSSH(t)
	const name = "locked.txt"
	dst := filepath.Join(s.Local, name)
	original := []byte("keep this file")
	lab.Write(t, dst, original)
	lab.Write(t, filepath.Join(s.Remote, name), []byte("replacement"))
	p, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		t.Fatal(err)
	}
	// Reading is allowed, but the open handle denies FILE_SHARE_DELETE.
	handle, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	a := browser(t, s)
	a.SelectFirst(true, name)
	a.Send("s")
	a.Expect("Confirm Overwrite", "REMOTE -> LOCAL")
	a.Send(terminal.Enter)
	a.Expect("SFTP download failed", "OK")
	assertFile(t, dst, original)
	noTemps(t, s.Local)
	a.Dismiss(terminal.Enter)
	a.CloseFiles()
	a.QuitActive()
}

func TestWindowsUnicodePath(t *testing.T) {
	s := openSSH(t)
	s.Local = filepath.Join(s.Local, "local \u6587\u6863")
	mkdir(t, s.Local)
	const name = "report \u6d4b\u8bd5.txt"
	data := []byte("wide paths")
	lab.Write(t, filepath.Join(s.Remote, name), data)
	a := browser(t, s)
	a.SelectFirst(true, name)
	a.Send("s")
	a.Expect("SFTP download complete", "OK")
	assertFile(t, filepath.Join(s.Local, name), data)
	a.Dismiss(terminal.Enter)
	a.CloseFiles()
	a.QuitActive()
}

func TestWindowsReservedName(t *testing.T) {
	// Recent Windows versions can treat CON.txt as an ordinary file.
	// Only that case depends on the host's DOS device-name rules.
	for _, tc := range []struct {
		label, name string
		allowed     bool
	}{
		{"Device", "CON", false},
		{"Stream", "report.txt:metadata", false},
		{"Extension", "CON.txt", filepath.IsLocal("CON.txt")},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s := openSSH(t)
			src := filepath.Join(s.Local, "document.txt")
			content := []byte("original")
			lab.Write(t, src, content)
			a := browser(t, s)
			a.SelectFirst(false, "document.txt")
			a.Rename(tc.name)
			if tc.allowed {
				a.Expect("› "+tc.name, "selected")
				assertFile(t, filepath.Join(s.Local, tc.name), content)
				absent(t, src)
			} else {
				a.Expect("Rename failed: invalid file name")
				assertFile(t, src, content)
			}
			a.CloseFiles()
			a.QuitActive()
		})
	}
}
