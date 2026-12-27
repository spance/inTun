package udprelay

import (
	"bytes"
	"net/netip"
	"strconv"
	"testing"
	"time"
)

func BenchmarkDatagramRoundTrip(b *testing.B) {
	for _, size := range []int{64, 1400, MaxDatagramSize} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			var buf bytes.Buffer
			frame := Frame{Type: FrameData, AssociationID: 1, Payload: make([]byte, size)}
			buf.Grow(size + 12)
			b.SetBytes(int64(size))
			b.ReportAllocs()
			for b.Loop() {
				buf.Reset()
				if err := WriteFrame(&buf, frame); err != nil {
					b.Fatal(err)
				}
				got, err := ReadFrame(&buf)
				if err != nil || len(got.Payload) != size {
					b.Fatalf("size=%d err=%v", len(got.Payload), err)
				}
			}
		})
	}
}

func BenchmarkActiveAssociation(b *testing.B) {
	r := NewAssociationRegistry(DefaultMaxAssociations)
	addr := netip.MustParseAddrPort("127.0.0.1:8080")
	now := time.Unix(100, 0)
	if _, err := r.Resolve(addr, now); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		id, err := r.Resolve(addr, now)
		if err != nil {
			b.Fatal(err)
		}
		if _, ok := r.Peer(id, now); !ok {
			b.Fatal("active peer disappeared")
		}
	}
}
