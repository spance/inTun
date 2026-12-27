# 002: Retire connection generations explicitly

**Accepted.** Cancellation alone cannot prevent callbacks and completed
resource acquisitions from arriving after Stop or Restart. Calling Stop while
holding a tunnel lock can also deadlock if the transport reports failure.

Allocate a new generation for each run. Detach resources while holding the
tunnel lock; cancel and stop them outside it. Check generation and state before
installing acquired resources. Close resources that lose this race. Delete is
terminal, even for a retained reference.

This requires testing completion order, not just final status. The monitor
only samples counters: polling it for readiness would reintroduce a delay and
confuse idle tunnels with failed ones.
