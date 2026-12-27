package sftp

import (
	"path/filepath"
	"strconv"
	"testing"
)

// A missing destination subtree keeps the benchmark independent of local disk
// latency except for one root lookup. The remote listing lives in memory.
func BenchmarkDirectoryPlan(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			entries := map[string]fakeRemoteEntry{"/src": fakeRemoteDir()}
			for i := range n {
				entries["/src/file"+strconv.Itoa(i)] = fakeRemoteFile("x")
			}
			client := NewClient(newFakeRemoteFS(entries))
			defer client.Close()
			req := SyncRequest{Direction: SyncDownload, Source: "/src", Target: filepath.Join(b.TempDir(), "dst"), Recursive: true}
			b.ReportAllocs()
			for b.Loop() {
				plan, err := client.Plan(b.Context(), req)
				if err != nil || plan.Summary().TotalBytes != int64(n) {
					b.Fatalf("plan: %v, expected %d bytes", err, n)
				}
			}
		})
	}
}
