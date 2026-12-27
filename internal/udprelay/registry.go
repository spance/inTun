package udprelay

import (
	"errors"
	"net/netip"
	"sync"
	"time"
)

// DefaultMaxAssociations bounds sockets and peer mappings per relay.
const DefaultMaxAssociations = 1024

// ErrAssociationLimit rejects a new peer without evicting active mappings.
var ErrAssociationLimit = errors.New("UDP association limit reached")

// AssociationRegistry keeps both lookup directions and last-seen times under one
// lock.
type AssociationRegistry struct {
	mu     sync.Mutex
	nextID uint32
	byPeer map[netip.AddrPort]*peerAssociation
	byID   map[uint32]*peerAssociation
	max    int
}

type peerAssociation struct {
	id       uint32
	peer     netip.AddrPort
	lastSeen time.Time
}

// NewAssociationRegistry uses the default capacity for nonpositive limits.
func NewAssociationRegistry(maxAssociations int) *AssociationRegistry {
	if maxAssociations <= 0 {
		maxAssociations = DefaultMaxAssociations
	}
	return &AssociationRegistry{
		nextID: 1,
		byPeer: make(map[netip.AddrPort]*peerAssociation),
		byID:   make(map[uint32]*peerAssociation),
		max:    maxAssociations,
	}
}

// Resolve refreshes an existing peer or assigns a nonzero ID to a new peer.
func (r *AssociationRegistry) Resolve(peer netip.AddrPort, now time.Time) (uint32, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Dual-stack sockets may represent the same IPv4 sender as ::ffff:a.b.c.d.
	peer = netip.AddrPortFrom(peer.Addr().Unmap(), peer.Port())
	if association := r.byPeer[peer]; association != nil {
		association.lastSeen = now
		return association.id, nil
	}
	if len(r.byID) >= r.max {
		return 0, ErrAssociationLimit
	}
	id := r.allocateID()
	association := &peerAssociation{id: id, peer: peer, lastSeen: now}
	r.byPeer[peer] = association
	r.byID[id] = association
	return id, nil
}

// Peer returns an immutable address and refreshes the association on reply.
func (r *AssociationRegistry) Peer(id uint32, now time.Time) (netip.AddrPort, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	association := r.byID[id]
	if association == nil {
		return netip.AddrPort{}, false
	}
	association.lastSeen = now
	return association.peer, true
}

// Delete removes both indexes for an association.
func (r *AssociationRegistry) Delete(id uint32) {
	r.mu.Lock()
	defer r.mu.Unlock()
	association := r.byID[id]
	if association == nil {
		return
	}
	delete(r.byID, id)
	delete(r.byPeer, association.peer)
}

// DeleteIfLastSeenBefore ignores stale close requests for peers active after cutoff.
func (r *AssociationRegistry) DeleteIfLastSeenBefore(id uint32, cutoff time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	association := r.byID[id]
	if association == nil || association.lastSeen.After(cutoff) {
		return false
	}
	delete(r.byID, id)
	delete(r.byPeer, association.peer)
	return true
}

// ExpireBefore removes entries last active at or before cutoff and returns their IDs.
func (r *AssociationRegistry) ExpireBefore(cutoff time.Time) []uint32 {
	r.mu.Lock()
	defer r.mu.Unlock()
	var expired []uint32
	for id, association := range r.byID {
		if association.lastSeen.After(cutoff) {
			continue
		}
		expired = append(expired, id)
		delete(r.byID, id)
		delete(r.byPeer, association.peer)
	}
	return expired
}

func (r *AssociationRegistry) allocateID() uint32 {
	for {
		id := r.nextID
		r.nextID++
		if r.nextID == 0 {
			r.nextID = 1
		}
		if id != 0 && r.byID[id] == nil {
			return id
		}
	}
}
