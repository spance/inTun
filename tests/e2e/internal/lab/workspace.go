// Package lab builds disposable workspaces and loopback services for the
// unmodified intun executable. No fixture opens a personal SSH profile.
package lab

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/terminal"
)

type Workspace struct {
	Home, Local, Remote, SSH, User, Binary string
	AgentSocket                            string
	ResourceLog                            string
}

func New(t *testing.T, binary string) *Workspace {
	t.Helper()
	base := t.TempDir()
	username := "fixture"
	if runtime.GOOS != "windows" {
		u, err := user.Current()
		if err != nil {
			t.Fatal(err)
		}
		username = u.Username
	}
	w := &Workspace{Home: filepath.Join(base, "home"), Local: filepath.Join(base, "local"),
		Remote: filepath.Join(base, "remote"), User: username, Binary: binary}
	w.SSH = filepath.Join(w.Home, ".ssh")
	for _, p := range []string{w.SSH, w.Local, w.Remote} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	w.Config(t, "")
	return w
}

func Write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func (w *Workspace) Config(t *testing.T, config string) {
	t.Helper()
	Write(t, filepath.Join(w.SSH, "config"), []byte(config))
}

func (w *Workspace) Command(args ...string) *exec.Cmd {
	cmd := exec.Command(w.Binary, args...)
	cmd.Dir = w.Local
	cmd.Env = []string{"HOME=" + w.Home, "XDG_CONFIG_HOME=" + w.Home, "TERM=xterm-256color", "COLORTERM=truecolor", "LANG=C.UTF-8"}
	if runtime.GOOS == "windows" {
		// Go resolves SSH profiles through USERPROFILE and history through APPDATA.
		// The executable and the relay must never inherit a real profile or agent.
		system := os.Getenv("SystemRoot")
		cmd.Env = append(cmd.Env, "SystemRoot="+system, "PATH="+filepath.Join(system, "System32"),
			"USERPROFILE="+w.Home, "APPDATA="+w.Home, "LOCALAPPDATA="+w.Home,
			"TEMP="+w.Home, "TMP="+w.Home, "USERNAME="+w.User)
	} else {
		cmd.Env = append(cmd.Env, "PATH=/usr/bin:/bin")
	}
	if w.AgentSocket != "" {
		cmd.Env = append(cmd.Env, "SSH_AUTH_SOCK="+w.AgentSocket)
	}
	return cmd
}

func (w *Workspace) Start(t *testing.T) *terminal.Terminal {
	t.Helper()
	root := filepath.Dir(w.Home)
	slash := filepath.ToSlash(root)
	redact := strings.NewReplacer(root, "<scratch>", slash, "<scratch>", strings.ReplaceAll(slash, "/", " / "), "<scratch>", w.User+"@", "<user>@")
	cmd := w.Command()
	if w.ResourceLog != "" {
		cmd.Env = append(cmd.Env, "INTUN_LOG="+w.ResourceLog, "INTUN_LOG_RESOURCES=1")
	}
	a := terminal.Start(t, cmd, redact)
	a.Expect("TUNNELS", "No tunnels")
	return a
}
