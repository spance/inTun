package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/spance/intun/internal/udprelay"
)

func isolateUserDirs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "APPDATA", "XDG_CONFIG_HOME"} {
		t.Setenv(key, dir)
	}
	return dir
}

func TestVersionDoesNotStartUI(t *testing.T) {
	var out bytes.Buffer
	cmd := command{stdout: &out}
	if err := cmd.run([]string{"--version"}); err != nil || out.String() != "inTun "+Version+"\n" {
		t.Fatalf("version: %q, %v", out.String(), err)
	}
}

func TestRelayDoesNotStartUIOrWriteDiagnosticsToStdout(t *testing.T) {
	var output, stderr bytes.Buffer
	cmd := command{relayInput: strings.NewReader(""), stdout: &output, stderr: &stderr, startUI: func(tea.Model) (tea.Model, error) {
		t.Fatal("relay started UI")
		return nil, nil
	}}
	err := cmd.run([]string{"relay"})
	if err == nil || !strings.Contains(err.Error(), "UDP relay failed") || output.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("relay err=%v stdout=%q stderr=%q", err, output.String(), stderr.String())
	}
}

func TestTargetRelayWritesOnlyReadyFrameOnEmptyInput(t *testing.T) {
	var output, stderr bytes.Buffer
	cmd := command{relayInput: strings.NewReader(""), stdout: &output, stderr: &stderr}
	token := base64.RawURLEncoding.EncodeToString([]byte("127.0.0.1:53"))
	if err := cmd.run([]string{"relay", "udp", "target", "--address-token", token}); err != nil {
		t.Fatal(err)
	}
	ready, err := udprelay.ReadFrame(&output)
	if err != nil || ready.Type != udprelay.FrameReady || output.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("ready=%v err=%v trailing=%d stderr=%q", ready, err, output.Len(), stderr.String())
	}
}

func TestMissingConfigStillRunsInteractiveProgram(t *testing.T) {
	isolateUserDirs(t)
	var stderr bytes.Buffer
	cmd := command{stderr: &stderr, startUI: func(model tea.Model) (tea.Model, error) {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		p := tea.NewProgram(model, tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithoutRenderer(),
			tea.WithoutSignalHandler(), tea.WithContext(ctx), tea.WithFilter(func(tea.Model, tea.Msg) tea.Msg { return tea.Quit() }))
		return p.Run()
	}}
	if err := cmd.run(nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "create tunnels manually") {
		t.Fatalf("missing fallback hint: %q", stderr.String())
	}
}

func TestConfiguredStartupReturnsLaunchError(t *testing.T) {
	home := isolateUserDirs(t)
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".ssh", "config"), []byte("Host example\n  HostName example.com\n  User test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	failure := errors.New("terminal not available")
	cmd := command{stderr: &stderr, startUI: func(model tea.Model) (tea.Model, error) {
		if model == nil {
			t.Fatal("missing initial model")
		}
		return nil, failure
	}}
	if err := cmd.run(nil); !errors.Is(err, failure) || stderr.Len() != 0 {
		t.Fatalf("run=%v stderr=%q", err, stderr.String())
	}
}

type closingModel struct {
	tea.Model
	closeErr error
	closed   int
}

func (m *closingModel) Close() error {
	m.closed++
	return errors.Join(m.closeErr, m.Model.(io.Closer).Close())
}

func TestExitClosesFinalModelAndPreservesBothErrors(t *testing.T) {
	isolateUserDirs(t)
	runErr := errors.New("program stopped")
	final := &closingModel{closeErr: errors.New("close failed")}
	cmd := command{stderr: io.Discard, startUI: func(initial tea.Model) (tea.Model, error) {
		final.Model = initial
		return final, runErr
	}}
	err := cmd.run(nil)
	if final.closed != 1 || !errors.Is(err, runErr) || !errors.Is(err, final.closeErr) {
		t.Fatalf("closed %d times, error=%v", final.closed, err)
	}
}
