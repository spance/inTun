// Package session defines the contracts shared by tunnel orchestration and transports.
// It contains no SSH client or terminal state. A connection handle is not a
// readiness signal: observers consume State transitions instead.
package session
