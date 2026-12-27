# Tunnel lifecycle

[Manager.Create](../../internal/tunnel/manager.go) takes a CreateRequest.
It clones the SSH profile and registers a Connecting row before calling the
executor. A returned handle means the row exists, not that the listener works.
A synchronous startup failure can return both a handle and an error.

| Current | Input | Result |
| --- | --- | --- |
| Connecting | Installed connection reports ReadyAt | Running; initialize sample time and remember the mapping |
| Connecting or Running | Failure | Error with a typed cause; detach and settle the run |
| Any retained row | Stop | Stopped; keep cumulative totals and the mapping |
| Any retained row | Restart | Connecting with a new generation and context |
| Any retained row | Delete | Remove membership, retire the run permanently |

An SSH handshake is not enough. TCP needs a listener. UDP also needs the
[relay handshake](../protocols/udp-relay.md). A failed attempt cannot displace
the last successful form defaults. History distinguishes alias, effective user,
host, port, jump route and forward mode.

## Concurrent work

The manager mutex protects membership. A tunnel lock protects its generation,
active handle and counters. [Runtime transitions](../../internal/tunnel/runtime.go)
detach under the lock, then cancel and stop outside it: Stop may invoke an observer.
A late connection or SFTP session is closed, not published. A stale callback must
not change the current run. [Metrics](../../internal/tunnel/metrics.go) settle the
old connection's outstanding deltas once, without touching the new rate baseline.

When changing this path, exercise callbacks delivered during Stop, a delayed
Connect after Delete, repeated Ready, and counters that reset independently.
See [runtime tests](../../internal/tunnel/runtime_test.go).
