package session

import (
	"errors"
	"fmt"
	"testing"
)

func TestWrapFailurePreservesTypedFailure(t *testing.T) {
	input := NewFailure(FailureUDPRelay, "startup", errors.New("not installed"))
	got := WrapFailure(FailureSSHConnection, "connect", input)
	if got == input {
		t.Fatal("WrapFailure returned the mutable input pointer")
	}
	if got.Code != FailureUDPRelay || got.Op != "startup" || got.Detail != "not installed" {
		t.Fatalf("WrapFailure() = %#v", got)
	}
}

func TestFailureKeepsCauseAcrossLayers(t *testing.T) {
	cause := errors.New("busy")
	inner := NewFailure(FailureLocalListen, "listen", cause)
	got := WrapFailure(FailureSSHConnection, "start", fmt.Errorf("forward: %w", inner))
	if !errors.Is(got, cause) || got.Code != FailureLocalListen || got.Op != "listen" || got.Error() != "LISTEN_FAILED: busy" {
		t.Fatalf("lost failure context: %+v", got)
	}
	if got := WrapFailure(FailureSSHConnection, "dial", cause); got.Code != FailureSSHConnection || !errors.Is(got, cause) {
		t.Fatalf("lost original cause: %v", got)
	}
	var none *Failure
	if none.Error() != "" || none.Unwrap() != nil || NewFailure(FailureCancelled, "start", nil).Error() != "CANCELLED" || NewFailure(FailureUnknown, "", cause).Error() != "busy" {
		t.Fatal("invalid fallback formatting")
	}
}
