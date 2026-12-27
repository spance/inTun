package e2e

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"github.com/spance/intun/tests/e2e/internal/terminal"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", filepath.Base(path), err)
	}
	return data
}

func TestHostTrust(t *testing.T) {
	for _, decision := range []string{"Accept", "Reject", "Changed", "InvalidFile"} {
		t.Run(decision, func(t *testing.T) {
			s := openSSH(t)
			path := filepath.Join(s.SSH, "known_hosts")
			valid := read(t, path)
			var initial []byte
			switch decision {
			case "Changed":
				initial = append(bytes.SplitN(valid, []byte(" "), 2)[0], ' ')
				initial = append(initial, read(t, filepath.Join(s.SSH, "authorized"))...)
			case "InvalidFile":
				initial = []byte("malformed host entry\n")
			}
			lab.Write(t, path, initial)
			listen := probe.Address(t, "tcp")
			a := pages.App{Terminal: s.Start(t)}
			check := a.Forbid("Running")
			a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
			if decision == "Accept" || decision == "Reject" {
				a.Expect("Unknown host key", s.Address(), s.Fingerprint())
				if decision == "Accept" {
					check()
					a.Send("a")
					a.Expect("Running")
					if !bytes.Equal(read(t, path), valid) {
						t.Fatal("approved key was not stored exactly once")
					}
					s.Hold()
					a.Send("r")
					a.Expect("Connecting")
					s.Release()
					a.Expect("Running")
					if !bytes.Equal(read(t, path), valid) {
						t.Fatal("reconnect duplicated host record")
					}
					a.QuitActive()
					return
				}
				a.Send("r")
			}
			a.Expect("Error", "Reconnect")
			switch decision {
			case "Changed":
				a.Expect("HOST_KEY_MISMATCH")
			case "InvalidFile":
				a.Expect("KNOWN_HOSTS_ERROR")
			}
			check()
			if !bytes.Equal(read(t, path), initial) {
				t.Fatal("unapproved change to known_hosts")
			}
			probe.Released(t, "tcp", listen)
			a.Quit()
		})
	}
}

func TestPassword(t *testing.T) {
	for _, decision := range []string{"Accept", "Retry", "Cancel"} {
		t.Run(decision, func(t *testing.T) {
			const answer = "accept-test"
			s := relayFixture(t, lab.RelayHost{Password: answer})
			listen := probe.Address(t, "udp")
			target := probe.UDPServer(t)
			a := pages.App{Terminal: s.Start(t)}
			a.Map(pages.LocalUDP, listen, target.Addr)
			a.Expect("Password required", "attempt 1/3")
			switch decision {
			case "Cancel":
				a.Send(terminal.Esc)
				a.Expect("Error", "Reconnect")
				probe.Released(t, "udp", listen)
				a.Quit()
				return
			case "Retry":
				a.Send("wrong" + terminal.Enter)
				a.Expect("Password required", "attempt 2/3")
			}
			check := a.Forbid(answer)
			a.Send(answer)
			a.Expect("***********")
			a.Send(terminal.Enter)
			a.Expect("Running")
			check()
			target.Exchange(t, listen)
			a.QuitActive()
			probe.Released(t, "udp", listen)
		})
	}
}

func TestEncryptedIdentity(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		t.Run(map[bool]string{false: "Unlock", true: "Cancel"}[cancel], func(t *testing.T) {
			phrase := "fixture-only"
			s := lab.Prepare(t, lab.New(t, binary), []byte(phrase))
			s.ServeSSH(t)
			a := pages.App{Terminal: s.Start(t)}
			listen := probe.Address(t, "tcp")
			a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
			a.Expect("passphrase required")
			if cancel {
				a.Send(terminal.Esc)
				a.Expect("Error", "Reconnect")
				probe.Released(t, "tcp", listen)
				a.Quit()
				return
			}
			a.Send(phrase)
			a.Expect("************")
			a.Send(terminal.Enter)
			a.Expect("Running")
			if err := probe.HTTP(listen, []byte("ok")); err != nil {
				t.Fatal(err)
			}
			a.QuitActive()
		})
	}
}
