# Architecture

Start at [cmd/intun](../cmd/intun/main.go). The command either runs a
noninteractive relay on standard streams or assembles the interactive application.
The interactive process owns logging, history, prompts, the executor, the manager
and the monitor. It shuts down runs before closing history.

| Question | Owner | Boundary |
| --- | --- | --- |
| Which destination and jumps does an alias mean? | [config](../internal/config) | Resolves a profile; does not dial it. |
| What is a forward or a connection event? | [session](../internal/session) | Types shared by the manager and the executor. No SSH library objects in snapshots. |
| Who can start or retire a run? | [tunnel](../internal/tunnel) | Owns ID, generation, status, metrics and successful mappings. |
| Who owns sockets, SSH channels and keepalives? | [platform](../internal/platform) | Implements the session contracts and adapts the SFTP driver. |
| Which data crosses a UDP session? | [udprelay](../internal/udprelay) | Framed streams and UDP sockets, independent of SSH. |
| May an existing file be replaced? | [sftp](../internal/sftp) | Plans and executes against one client. No UI state. |
| What should be visible and actionable? | [tui](../internal/tui) | Owns drafts and input focus. Commands return messages to the event loop. |

[monitor](../internal/monitor) samples counters, never probes the network.
[logging](../internal/logging) owns the optional diagnostic sink.
[testutil](../internal/testutil) is for tests only.

## Follow a change

- [Tunnel lifecycle](design/tunnel-lifecycle.md): a run outlives a form and may
  complete after a restart. See [one mapping per tunnel](decisions/001-forward-model.md)
  and [generation-based ownership](decisions/002-session-lifecycle.md).
- [SFTP transfer](design/sftp-transfer.md): follow a file from selection through
  preflight, approval and [per-file installation](decisions/003-atomic-transfer.md).
- [TUI architecture](design/tui-architecture.md): where to put new interactions,
  renderers and tests.
- [UDP wire format](protocols/udp-relay.md): role selection, readiness and limits.

See [development](development.md), [testing](testing.md) and
[troubleshooting](troubleshooting.md). Files under `superpowers/` are historical
proposals; they do not define current behavior.
