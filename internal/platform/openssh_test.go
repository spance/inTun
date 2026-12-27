//go:build openssh && (darwin || linux)

package platform

import (
	"bytes"
	"context"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"testing"
	"time"

	"github.com/spance/intun/internal/session"
	"github.com/spance/intun/internal/sftp"
	"github.com/spance/intun/internal/testutil"
	"golang.org/x/crypto/ssh"
)

func TestOpenSSH(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("run the OpenSSH test as an unprivileged user")
	}
	home := testutil.Home(t)
	hostKey := generateTestKey(t, home, "host")
	identity := generateTestKey(t, home, "identity")
	pub, err := os.ReadFile(hostKey + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	key, _, _, _, err := ssh.ParseAuthorizedKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	echo := startEchoServer(t)
	const listen = "127.0.0.1:0"
	for _, spec := range []session.ForwardSpec{
		{Type: session.Local, LocalAddr: listen, RemoteAddr: echo},
		{Type: session.Remote, LocalAddr: echo, RemoteAddr: listen},
	} {
		t.Run(spec.Type.String(), func(t *testing.T) {
			conn := connectOpenSSH(t, spec, hostKey, ssh.FingerprintSHA256(key), identity)
			listener := waitForForwardListener(t, conn)
			roundTripTCP(t, listener.Addr().String(), "OpenSSH")
			waitForNonZeroStats(t, conn)
			if err := conn.probe(); err != nil {
				t.Fatal(err)
			}
			if spec.Type == session.Local {
				testOpenSSHSFTP(t, conn)
			}
		})
	}
}

func generateTestKey(t *testing.T, dir, name string) string {
	t.Helper()
	file := filepath.Join(dir, name)
	cmd := exec.CommandContext(t.Context(), "ssh-keygen", "-q", "-t", "ed25519", "-C", "intun-test", "-N", "", "-f", file)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generate %s key: %v: %s", name, err, out)
	}
	return file
}

// Hand sshd only the already accepted loopback socket, never a listening
// port. No system configuration, agent or persistent authorized keys are used.
func connectOpenSSH(t *testing.T, spec session.ForwardSpec, hostKey, fingerprint, identity string) *SSHConnection {
	t.Helper()
	account, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	address := listener.Addr().String()
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &session.SSHConfig{Host: host, Port: port, User: account.Username, IdentityFile: identity, IdentitiesOnly: true}
	auth := &session.AuthContext{Cancel: t.Context(), Prompt: func(_ context.Context, req session.AuthRequest) (session.AuthResponse, error) {
		match := req.Type == session.AuthRequestHostKey && req.Host == address && req.Fingerprint == fingerprint
		return session.AuthResponse{Accept: match}, nil
	}}
	conn, err := NewExecutor().Connect(auth, cfg, spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Stop() })
	if err := listener.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	peer, err := listener.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	socket, err := peer.File()
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	cmd := exec.CommandContext(t.Context(), "sshd", "-i", "-e", "-f", os.DevNull, "-h", hostKey,
		// The one-shot server reads only our key inside t.TempDir. StrictModes
		// would reject its world-writable /tmp ancestor on Linux.
		"-o", "LogLevel=ERROR", "-o", "StrictModes=no",
		"-o", "AuthorizedKeysFile="+identity+".pub", "-o", "AllowUsers="+account.Username,
		"-o", "AuthenticationMethods=publickey", "-o", "PermitUserRC=no",
		"-o", "PermitOpen=127.0.0.1:*", "-o", "PermitListen=127.0.0.1:*",
		"-o", "ForceCommand=internal-sftp", "-o", "Subsystem=sftp internal-sftp")
	var diagnostics bytes.Buffer
	cmd.Args[0] = cmd.Path
	cmd.Stdin, cmd.Stdout, cmd.Stderr = socket, socket, &diagnostics
	cmd.WaitDelay = time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Wait()
		if t.Failed() {
			t.Logf("sshd: %s", diagnostics.String())
		}
	})
	return conn.(*SSHConnection)
}

func testOpenSSHSFTP(t *testing.T, conn *SSHConnection) {
	t.Helper()
	remote := filepath.Join(t.TempDir(), "remote.txt")
	if err := os.WriteFile(remote, []byte("remote-data"), 0600); err != nil {
		t.Fatal(err)
	}
	fs, err := conn.NewSFTPClient()
	if err != nil {
		t.Fatal(err)
	}
	client := sftp.NewClient(fs)
	defer client.Close()
	verifySFTPRoundTrip(t, client, remote)
	info, err := os.Stat(remote)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0600 {
		t.Fatalf("overwrite changed private file permissions: %04o, want 0600", mode)
	}
	t.Run("directory", func(t *testing.T) { testOpenSSHDirectory(t, client) })
}

func testOpenSSHDirectory(t *testing.T, client *sftp.Client) {
	t.Helper()
	source := t.TempDir()
	if err := os.Symlink(".", filepath.Join(source, "cycle")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "denied"), []byte("private"), 0000); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "ok"), []byte("ok"), 0600); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	plan, err := client.Plan(t.Context(), sftp.SyncRequest{
		Direction: sftp.SyncDownload, Source: source, Target: dest, Recursive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.NeedsConfirmation() {
		t.Fatal("directory download did not require confirmation")
	}
	report, err := client.Execute(t.Context(), plan.Confirmed(), nil)
	if err != nil || report.FilesCopied != 1 || report.SkippedCount != 2 {
		t.Fatalf("directory transfer: %+v, err=%v", report, err)
	}
	names, err := os.ReadDir(dest)
	if err != nil || len(names) != 1 || names[0].Name() != "ok" {
		t.Fatalf("unexpected downloaded files: %v, err=%v", names, err)
	}
}
