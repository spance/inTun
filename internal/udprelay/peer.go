package udprelay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

// PeerHooks reports dropped datagrams and remote errors without ending a session.
type PeerHooks struct {
	OnDrop             func(peer *net.UDPAddr, err error)
	OnAssociationError func(id uint32, message string)
}

// PeerRelay owns the UDP listener and multiplexes peer datagrams over a transport.
type PeerRelay struct {
	listener  *net.UDPConn
	transport FrameTransport
	registry  *AssociationRegistry
	options   RelayOptions
	hooks     PeerHooks
	closeOnce sync.Once
}

// NewPeerRelay takes ownership of the listener and transport.
func NewPeerRelay(listener *net.UDPConn, transport FrameTransport, options RelayOptions, hooks PeerHooks) *PeerRelay {
	options = options.withDefaults()
	return &PeerRelay{
		listener:  listener,
		transport: transport,
		registry:  NewAssociationRegistry(options.MaxAssociations),
		options:   options,
		hooks:     hooks,
	}
}

// Serve runs until cancellation or stream termination. Use a new relay for each
// session.
func (r *PeerRelay) Serve(ctx context.Context) error {
	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		errCh <- r.readDatagrams(ctx)
	}()
	go func() {
		defer wg.Done()
		errCh <- r.readFrames(ctx)
	}()

	var result error
	select {
	case <-ctx.Done():
		result = ctx.Err()
	case result = <-errCh:
	}
	_ = r.Close()
	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if isClosedError(result) {
		return nil
	}
	return result
}

// Close releases owned resources once.
func (r *PeerRelay) Close() error {
	var result error
	r.closeOnce.Do(func() {
		if err := r.listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			result = err
		}
		if err := r.transport.Close(); err != nil && result == nil && !isClosedError(err) {
			result = err
		}
	})
	return result
}

func (r *PeerRelay) readDatagrams(ctx context.Context) error {
	buffer := make([]byte, MaxDatagramSize)
	// Keep a fixed deadline between sweeps. A busy peer must not postpone
	// expiry of other peers indefinitely by resetting it on every packet.
	nextSweep := time.Now().Add(r.options.SweepInterval)
	_ = r.listener.SetReadDeadline(nextSweep)
	for {
		n, peer, err := r.listener.ReadFromUDPAddrPort(buffer)
		now := time.Now()
		if !now.Before(nextSweep) && ctx.Err() == nil {
			if sweepErr := r.expireAssociations(now); sweepErr != nil {
				return sweepErr
			}
			nextSweep = now.Add(r.options.SweepInterval)
			_ = r.listener.SetReadDeadline(nextSweep)
		}
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			return fmt.Errorf("read UDP peer datagram: %w", err)
		}
		associationID, err := r.registry.Resolve(peer, now)
		if err != nil {
			if r.hooks.OnDrop != nil {
				r.hooks.OnDrop(net.UDPAddrFromAddrPort(peer), err)
			}
			continue
		}
		payload := append([]byte(nil), buffer[:n]...)
		if err := r.transport.WriteFrame(Frame{Type: FrameData, AssociationID: associationID, Payload: payload}); err != nil {
			return fmt.Errorf("write peer relay frame: %w", err)
		}
	}
}

func (r *PeerRelay) readFrames(ctx context.Context) error {
	for {
		frame, err := r.transport.ReadFrame()
		if err != nil {
			if ctx.Err() != nil || isClosedError(err) {
				return nil
			}
			return fmt.Errorf("read peer relay frame: %w", err)
		}
		switch frame.Type {
		case FrameData:
			peer, ok := r.registry.Peer(frame.AssociationID, time.Now())
			if !ok {
				continue
			}
			if _, err := r.listener.WriteToUDPAddrPort(frame.Payload, peer); err != nil {
				if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
					return nil
				}
				return fmt.Errorf("write UDP peer datagram: %w", err)
			}
		case FrameClose:
			r.registry.DeleteIfLastSeenBefore(frame.AssociationID, time.Now().Add(-r.options.IdleTimeout))
		case FrameError:
			r.registry.Delete(frame.AssociationID)
			if r.hooks.OnAssociationError != nil {
				r.hooks.OnAssociationError(frame.AssociationID, string(frame.Payload))
			}
		default:
			return fmt.Errorf("%w: unexpected peer frame type %d", ErrInvalidFrame, frame.Type)
		}
	}
}

func (r *PeerRelay) expireAssociations(now time.Time) error {
	for _, id := range r.registry.ExpireBefore(now.Add(-r.options.IdleTimeout)) {
		if err := r.transport.WriteFrame(Frame{Type: FrameClose, AssociationID: id}); err != nil {
			return fmt.Errorf("close peer association: %w", err)
		}
	}
	return nil
}
