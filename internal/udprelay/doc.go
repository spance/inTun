// Package udprelay preserves datagram boundaries over an ordered byte stream.
// A peer relay maps UDP senders to association IDs. A target relay maps those
// IDs to connected sockets; neither role depends on an SSH implementation.
package udprelay
