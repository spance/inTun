package e2e

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Microsoft/go-winio"
	"github.com/spance/intun/tests/e2e/internal/lab"
	"github.com/spance/intun/tests/e2e/internal/pages"
	"github.com/spance/intun/tests/e2e/internal/probe"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/sys/windows"
)

func TestWindowsNamedPipeAgent(t *testing.T) {
	s := lab.Prepare(t, lab.New(t, binary), nil)
	identity := filepath.Join(s.SSH, "identity")
	private, err := ssh.ParseRawPrivateKey(read(t, identity))
	if err != nil {
		t.Fatal(err)
	}
	keys := agent.NewKeyring()
	if err := keys.Add(agent.AddedKey{PrivateKey: private}); err != nil {
		t.Fatal(err)
	}
	// The only key the fixture accepts is now exclusively in the test agent.
	if err := os.Remove(identity); err != nil {
		t.Fatal(err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	s.AgentSocket = `\\.\pipe\intun-e2e-` + rand.Text()
	pipe, err := winio.ListenPipe(s.AgentSocket, &winio.PipeConfig{
		SecurityDescriptor: "D:P(A;;GA;;;" + user.User.Sid.String() + ")",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pipe.Close() })
	go func() {
		conn, err := pipe.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = agent.ServeAgent(keys, conn)
	}()
	profile, _, _ := strings.Cut(s.Profile("lab"), " IdentitiesOnly")
	s.Config(t, profile+" IdentitiesOnly no\n IdentityAgent SSH_AUTH_SOCK\n")
	s.ServeSSH(t)
	listen := probe.Address(t, "tcp")
	a := pages.App{Terminal: s.Start(t)}
	a.Map(pages.LocalTCP, listen, probe.HTTPServer(t))
	a.Expect("Running")
	if err := probe.HTTP(listen, []byte("named pipe")); err != nil {
		t.Fatal(err)
	}
	a.QuitActive()
	probe.Released(t, "tcp", listen)
}
