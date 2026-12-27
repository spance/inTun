//go:build !windows

package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

func specialFiles(t *testing.T, dir string) {
	t.Helper()
	for link, target := range map[string]string{"cycle": ".", "alias": "report", "broken": "missing"} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "denied"), []byte("old"), 0000); err != nil {
		t.Fatal(err)
	}
}

func checkFileMode(t *testing.T, dst string) {
	t.Helper()
	if info, err := os.Stat(dst); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("private destination permissions changed")
	}
}
