package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spance/intun/internal/testutil"
)

func BenchmarkParseSSHConfig(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			dir := filepath.Join(testutil.Home(b), ".ssh")
			if err := os.Mkdir(dir, 0700); err != nil {
				b.Fatal(err)
			}
			var text strings.Builder
			for i := range n {
				fmt.Fprintf(&text, "Host node%d\n HostName node%d.example.com\n", i, i)
			}
			text.WriteString("Host *\n User test\n Port 2222\n")
			if err := os.WriteFile(filepath.Join(dir, "config"), []byte(text.String()), 0600); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				hosts, err := ParseSSHConfig()
				if err != nil || len(hosts) != n {
					b.Fatalf("hosts=%d err=%v", len(hosts), err)
				}
			}
		})
	}
}
