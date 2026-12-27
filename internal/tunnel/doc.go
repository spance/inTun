// Package tunnel owns tunnel identity, connection generations and traffic samples.
// The manager lock guards membership. Each tunnel guards its own runtime;
// transport shutdown and callbacks must not run under either lock.
package tunnel
