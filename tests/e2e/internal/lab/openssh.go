package lab

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// OpenSSH starts one inetd-mode sshd per accepted socket. It cannot serve
// shells or read the account's authorized_keys. File operations start in Remote.
func (s *Endpoint) OpenSSH(t *testing.T) {
	t.Helper()
	s.OpenSSHForwarding(t, "yes")
}

// OpenSSHForwarding can reject the opposite direction even when the client
// and server share one loopback network namespace.
func (s *Endpoint) OpenSSHForwarding(t *testing.T, direction string) {
	t.Helper()
	path, err := exec.LookPath("sshd")
	if err != nil {
		t.Fatal("OpenSSH acceptance needs sshd in PATH")
	}
	ctx := t.Context()
	s.serve(t, func(conn *net.TCPConn) {
		file, err := conn.File()
		if err != nil {
			if ctx.Err() == nil {
				t.Error("copy accepted socket:", err)
			}
			return
		}
		defer file.Close()
		args := []string{"-i", "-e", "-f", os.DevNull, "-h", s.file("host")}
		for _, option := range []string{
			// Only the generated key inside t.TempDir is authorized. Its
			// /tmp ancestor is normally world-writable on Linux.
			"StrictModes=no",
			"LogLevel=ERROR", "AuthorizedKeysFile=" + s.file("authorized"), "AllowUsers=" + s.User,
			"AuthenticationMethods=publickey", "PermitUserRC=no", "PermitTTY=no",
			"AllowTcpForwarding=" + direction,
			"PermitOpen=127.0.0.1:* localhost:* [::1]:*", "PermitListen=127.0.0.1:*",
			"ForceCommand=internal-sftp -d " + s.Remote, "Subsystem=sftp internal-sftp",
		} {
			args = append(args, "-o", option)
		}
		cmd := exec.CommandContext(ctx, path, args...)
		cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=" + s.Home}
		var diag bytes.Buffer
		cmd.Stdin, cmd.Stdout, cmd.Stderr = file, file, &diag
		cmd.WaitDelay = time.Second
		if err := cmd.Start(); err != nil {
			if ctx.Err() == nil {
				t.Error("sshd start:", err)
			}
			return
		}
		if err := cmd.Wait(); err != nil && ctx.Err() == nil && diag.Len() > 0 {
			msg := strings.NewReplacer(s.User, "<user>", s.Home, "<scratch>").Replace(diag.String())
			s.mu.Lock()
			s.diagnostic = strings.TrimSpace(msg)
			s.mu.Unlock()
		}
	})
}
