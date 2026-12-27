package testutil

import "testing"

// Home isolates the SSH configuration, known_hosts and agent for one test.
// UserHomeDir reads USERPROFILE on Windows and HOME on Unix.
func Home(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("SSH_AUTH_SOCK", "")
	return dir
}
