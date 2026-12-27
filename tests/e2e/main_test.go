package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	if os.Geteuid() == 0 {
		fmt.Fprintln(os.Stderr, "Run acceptance as an unprivileged user")
		return 1
	}
	if path := os.Getenv("INTUN_E2E_BIN"); path != "" {
		if !filepath.IsAbs(path) {
			fmt.Fprintln(os.Stderr, "INTUN_E2E_BIN must be absolute")
			return 1
		}
		binary = path
	} else {
		tmp, err := os.MkdirTemp("", "intun-e2e-")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer os.RemoveAll(tmp)
		binary = filepath.Join(tmp, "intun")
		if runtime.GOOS == "windows" {
			binary += ".exe"
		}
		build := exec.Command("go", "build", "-mod=readonly", "-trimpath", "-o", binary, "./cmd/intun")
		build.Dir = "../.."
		build.Stdout, build.Stderr = os.Stdout, os.Stderr
		if build.Run() != nil {
			return 1
		}
	}
	return m.Run()
}
