package session

import (
	"errors"
	"strings"
)

// FailureCode identifies a failure independently of transport error text.
type FailureCode string

const (
	FailureUnknown           FailureCode = "UNKNOWN"
	FailureCancelled         FailureCode = "CANCELLED"
	FailureInvalidForward    FailureCode = "INVALID_FORWARD"
	FailureKnownHosts        FailureCode = "KNOWN_HOSTS_ERROR"
	FailureHostKeyUnknown    FailureCode = "HOST_KEY_UNKNOWN"
	FailureHostKeyNotCached  FailureCode = "HOST_KEY_NOT_CACHED"
	FailureSSHAuth           FailureCode = "SSH_AUTH_FAILED"
	FailureSSHConnection     FailureCode = "SSH_CONNECTION_FAILED"
	FailureSSHConnectionLost FailureCode = "SSH_CONNECTION_LOST"
	FailureSSHKeepalive      FailureCode = "SSH_KEEPALIVE_FAILED"
	FailureLocalListen       FailureCode = "LISTEN_FAILED"
	FailureUDPListen         FailureCode = "UDP_LISTEN_FAILED"
	FailureUDPTarget         FailureCode = "UDP_TARGET_FAILED"
	FailureHostKeyMismatch   FailureCode = "HOST_KEY_MISMATCH"
	FailureRemoteListen      FailureCode = "REMOTE_LISTEN_FAILED"
	FailureUDPRelay          FailureCode = "UDP_RELAY_FAILED"
)

// Failure records the operation, display detail and original error.
type Failure struct {
	Code   FailureCode
	Op     string
	Detail string
	Cause  error
}

// Error formats the code and detail for diagnostics.
func (f *Failure) Error() string {
	if f == nil {
		return ""
	}
	detail := strings.TrimSpace(f.Detail)
	if detail == "" && f.Cause != nil {
		detail = f.Cause.Error()
	}
	if detail == "" {
		return string(f.Code)
	}
	if f.Code == FailureUnknown {
		return detail
	}
	return string(f.Code) + ": " + detail
}

// Unwrap returns the underlying transport cause.
func (f *Failure) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.Cause
}

// NewFailure classifies a cause at the point of failure.
func NewFailure(code FailureCode, op string, cause error) *Failure {
	failure := &Failure{Code: code, Op: op, Cause: cause}
	if cause != nil {
		failure.Detail = cause.Error()
	}
	return failure
}

// WrapFailure preserves a more specific code and its original cause across layers.
func WrapFailure(code FailureCode, op string, err error) *Failure {
	var failure *Failure
	if errors.As(err, &failure) {
		copy := *failure
		return &copy
	}
	return NewFailure(code, op, err)
}
