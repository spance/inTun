package udprelay

import (
	"net/netip"
	"testing"
	"time"
)

func TestAssociationRegistryReusesAndResolvesPeer(t *testing.T) {
	registry := NewAssociationRegistry(8)
	now := time.Now()
	peer := netip.MustParseAddrPort("127.0.0.1:12345")

	first, err := registry.Resolve(peer, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := registry.Resolve(netip.MustParseAddrPort("[::ffff:127.0.0.1]:12345"), now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if first == 0 || first != second {
		t.Fatalf("association IDs = %d/%d, want one non-zero ID", first, second)
	}
	resolved, ok := registry.Peer(first, now.Add(2*time.Second))
	if !ok || resolved != peer {
		t.Fatalf("Peer(%d) = %v/%v, want %s", first, resolved, ok, peer)
	}
	ipv6 := netip.MustParseAddrPort("[fe80::1%test]:12345")
	other, err := registry.Resolve(ipv6, now)
	if err != nil || other == first {
		t.Fatalf("IPv6 association = %d, err=%v", other, err)
	}
	if got, ok := registry.Peer(other, now); !ok || got != ipv6 {
		t.Fatalf("IPv6 peer = %v, ok=%v", got, ok)
	}
}

func TestAssociationRegistryExpiresAndDeletes(t *testing.T) {
	registry := NewAssociationRegistry(8)
	now := time.Now()
	oldID, err := registry.Resolve(netip.MustParseAddrPort("127.0.0.1:1001"), now)
	if err != nil {
		t.Fatal(err)
	}
	newID, err := registry.Resolve(netip.MustParseAddrPort("127.0.0.1:1002"), now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	expired := registry.ExpireBefore(now.Add(30 * time.Second))
	if len(expired) != 1 || expired[0] != oldID {
		t.Fatalf("expired = %v, want [%d]", expired, oldID)
	}
	if registry.Len() != 1 {
		t.Fatalf("registry length = %d, want 1", registry.Len())
	}
	registry.Delete(newID)
	if registry.Len() != 0 {
		t.Fatalf("registry length after delete = %d, want 0", registry.Len())
	}
}

func TestAssociationRegistryEnforcesLimitAndProtectsActiveEntries(t *testing.T) {
	registry := NewAssociationRegistry(1)
	now := time.Now()
	id, err := registry.Resolve(netip.MustParseAddrPort("127.0.0.1:1001"), now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Resolve(netip.MustParseAddrPort("127.0.0.1:1002"), now); err != ErrAssociationLimit {
		t.Fatalf("Resolve() error = %v, want ErrAssociationLimit", err)
	}
	if registry.DeleteIfLastSeenBefore(id, now.Add(-time.Second)) {
		t.Fatal("active association should not be deleted by an old close frame")
	}
	if !registry.DeleteIfLastSeenBefore(id, now) {
		t.Fatal("idle association should be deleted at the cutoff")
	}
}
