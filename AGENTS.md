# inTun - AI Context Reference

## Project Identity
- **Purpose**: Interactive SSH Tunnel manager with TUI interface, cross-platform, pure Go implementation
- **Language**: Go 1.26.12+
- **UI Framework**: Bubble Tea v2 + Bubbles v2 + Lip Gloss v2
- **SSH Implementation**: golang.org/x/crypto/ssh (no external ssh/ssh.exe dependencies)

## Architecture

```
cmd/intun/
  └── main.go                  # Entry point, Version variable injected via ldflags

internal/
  ├── config/
  │   └── config.go            # OpenSSH config resolver: Include, wildcard defaults, identities, ProxyJump, GroupLabels
  ├── session/
  │   ├── session.go           # SSH profiles, endpoints, state events, connection and executor contracts
  │   ├── forward.go / addr.go # ForwardSpec direction/protocol model and address parsing
  │   ├── auth.go              # Cancellable prompts and per-question deadlines
  │   └── failure.go           # Typed transport failures
  ├── platform/
  │   ├── platform_ssh.go      # SSHExecutor connection and ProxyJump orchestration
  │   ├── handshake.go         # Dial and handshake cancellation; pause network timeout for prompts
  │   ├── ssh_connection.go    # Thread-safe SSH runtime, state notifications and forward ownership
  │   ├── health.go            # Independent SSH keepalive and cached RTT
  │   ├── sftp.go              # SFTP driver adapter and connection-loss classification
  │   ├── forward_dispatch.go  # Forwarder selection for TCP and UDP implementations
  │   ├── forward.go           # Shared TCP accept loop, cancellable sockets and per-mode routing
  │   ├── socks5.go            # Stream-exact SOCKS5 parser with IPv4/domain/IPv6 support
  │   ├── auth.go              # Agent, private key/passphrase, password, and keyboard-interactive auth
  │   ├── agent_socket_*.go    # Unix socket / Windows named-pipe SSH agent adapters
  │   ├── udp_forward.go       # Local/Remote UDP composition and remote relay startup handshake
  │   ├── udp_forward_runtime.go # Shared UDP relay process lifecycle and failure propagation
  │   ├── udp_frame_transport.go # UDP payload accounting over the framed transport
  │   ├── bounded_buffer.go    # Bounded relay diagnostics captured from remote sessions
  │   ├── known_hosts.go       # Host key verification and serialized recheck before append
  │   └── counted_conn.go      # Traffic counting wrapper for net.Conn
  ├── testutil/
  │   └── platform.go          # MockConnection + MockExecutor shared only by tests
  ├── tunnel/
  │   ├── tunnel.go            # Domain model and immutable snapshots
  │   ├── manager.go           # CRUD, executor orchestration, and SFTP access
  │   ├── runtime.go           # Generation-safe connection lifecycle
  │   ├── metrics.go           # Cumulative counters and rate sampling
  │   └── history.go           # Last successful mappings per profile and forward mode
  ├── monitor/
  │   └── monitor.go           # Synchronous statistics sampling at 1s intervals, no network I/O
  ├── sftp/
  │   ├── client.go            # Context-aware serialized SFTP operation lifecycle
  │   ├── preview.go           # Shared, bounded regular-file previews for both panels
  │   ├── atomic_transfer.go   # Temporary-file writes and atomic local/remote replacement
  │   ├── sync_endpoint.go     # Local and remote filesystem operations
  │   ├── sync_plan.go         # Session-bound immutable file and directory manifests
  │   └── sync_execute.go      # Plan validation, execution, progress and skip handling
  ├── udprelay/
  │   ├── protocol.go          # Versioned, length-delimited UDP frame codec
  │   ├── transport.go         # Concurrent-safe framed stream transport abstraction
  │   ├── registry.go          # Bounded local peer/association mapping
  │   ├── peer.go              # UDP listener role and peer/association routing
  │   ├── target.go            # Fixed-target role, per-association sockets, limits, idle cleanup
  │   ├── server.go            # Relay options and stream-oriented target entry point
  │   └── command.go           # Hidden intun relay command used over SSH
  └── tui/
      ├── tui.go / state.go    # Root model, shared notices and application lifetime
      ├── update.go / keys.go  # Shared focus order for rendering, key presses and paste
      ├── shortcuts.go / help.go # Contextual command bar and scrollable key reference
      ├── components.go        # Bubbles v2 text input and help styling
      ├── selection.go         # Cursor and scroll window for hosts, tunnel types and files
      ├── auth.go              # Serialized Tea prompt handling and expiry
      ├── tunnel_list.go       # Shared snapshot and selection for both tunnel views
      ├── tunnel_grid.go       # Compact table breakpoints and page size
      ├── tunnel_render.go / tunnel_metrics.go # Detailed routes and aligned traffic columns
      ├── traffic.go           # Bounded traffic history and flow graph
      ├── wizard.go            # Host and forward selection; only the root commits drafts
      ├── host_select.go       # Cached SSH host search and manual destination input
      ├── tunnel_form.go       # Type, address validation and per-profile recent defaults
      ├── modal.go             # Reusable full-screen modal overlay
      ├── tunnel_create_confirm.go # Confirm the exact pending remote UDP bind
      ├── sftp_page.go         # File browser state, message handling and spinner
      ├── sftp_session.go      # Session lifetime and cancellable operation generations
      ├── sftp_panel.go        # Local and remote paths, selections and listings
      ├── sftp_actions.go      # Browser, confirmation and drawer key handling
      ├── sftp_commands.go     # Directory navigation Tea commands
      ├── sftp_file_commands.go # Preview, rename, and refresh Tea commands
      ├── sftp_sync_commands.go # Preflight, planning, and transfer-result orchestration
      ├── host_view.go         # Host selector and manual destination rendering
      ├── tunnel_form_view.go  # Tunnel type and address form rendering
      ├── overlay_view.go      # Authentication, confirmation, and status overlays
      ├── sftp_layout.go       # Shared row budget for scrolling, panels and drawers
      ├── sftp_render.go       # Focused or dual-panel file listings
      ├── sftp_columns.go      # Common column widths for the header and file rows
      └── sftp_drawer_view.go  # Preview, rename, loading and transfer progress
```

## Key Implementation Details

### Forward Model
- Each Tunnel owns exactly one ForwardSpec with one direction and one protocol: TCP or UDP, never both
- TCP and UDP tunnels are independent and can run concurrently, including on the same numeric port because their socket namespaces are separate
- Local/Remote describe where the listener is created; the opposite side is the target
- A future combined TCP+UDP UX should group two child ForwardSpecs rather than add a `ProtocolBoth` branch throughout the forwarding stack

### SSH Connection Flow
1. Manager.Create()/CreateWithProtocol() builds a ForwardSpec -> executor.Connect()
2. SSHExecutor.Connect() receives the resolved config and connects to each jump and destination
3. HostKeyCallback wraps VerifyHostKey() with original host:port
4. VerifyHostKey() reads ~/.ssh/known_hosts and passes the configured host:port to the verifier
5. Only unknown keys trigger an AuthContext.Request() prompt. Changed keys and unreadable or malformed files fail verification.
6. After approval, Add() rechecks the file, skips an identical entry, rejects a conflict and appends only a new key

### Connection Health
- TCP keepalive: 30s interval via net.Dialer.KeepAlive
- SSH keepalive: each session probes every 5s with a 5s timeout
- Connection loss: detected via keepalive failure + client.Wait() error
- No ping-fail-count based detection (removed due to false positives)

### Thread Safety
- **SSHConnection**: Stop cancels the run's TCP sockets and dials, then closes jump and destination transports before listeners. Late clients and forwards are closed on arrival.
- **Tunnel**: private mutable runtime state; external consumers receive immutable `Snapshot` values
- **Manager**: generation IDs and per-run contexts reject late Connect and SFTP open results after Stop/Delete/Restart. Delete is terminal even for stale references.
- **Monitor**: calls Sampler.Sample() synchronously; readiness and failures arrive separately via Connection.Observe()
- **KnownHosts**: an in-process RWMutex serializes recheck and append across tunnels. No lock is held during user prompts or shared with external SSH processes.
- **Auth requests**: one Tea command receives from session.Prompts; cancellation dismisses only the matching prompt
- **SFTP Client**: a context-aware operation gate serializes work. CloseContext releases queued callers with ErrClientClosed before waiting for the driver to close.
- **SFTP ProgressInfo**: RWMutex protects transfer progress; TUI reads via Snapshot()
- **SFTP commands**: Tea commands capture their inputs, never a mutable page reference. Navigation and transfer have separate generations, each result consumed at most once. An automatic refresh waits for pending navigation.
- **SFTP exit**: cancellation is immediate and client close runs asynchronously. Leaving the list cancels a pending open; a late client is closed without switching screens.

### Statistics
- Interval: 1 second (monitor tick)
- TX and RX deltas handle counter resets independently. Failure, stop, restart and deletion settle the detached connection once without changing the next run's rates.
- RTT: sampled from the SSH keepalive cache, independent of monitor ticks
- Speed: ↑/↓ prefix, TX/RX for totals
- Format units: KB, MB only (no B)

### Authentication
- Supports multiple `IdentityFile` entries, encrypted keys, `IdentityAgent`, and `IdentitiesOnly`
- SSH agent uses Unix sockets or Windows OpenSSH named pipes
- Supports `Include`, wildcard defaults, and comma-separated ProxyJump chains
- Host key verification with interactive prompt
- Password and keyboard-interactive auth ask one question at a time; the 10s handshake timer pauses during each prompt

### UI Layout
- Tab switches between detailed tunnels and a compact table without moving the selection. Summary, visible rows and shortcuts share one snapshot.
- Press ? outside text input and dialogs for contextual help. Only the topmost layer handles input; below 32x8, hidden dialogs cannot be approved.
- During host filtering, printable keys edit the query. Arrows navigate, Esc clears the filter. Both host inputs accept paste.
- SFTP uses dual panels on wide terminals and the focused panel on compact terminals
- SFTP reserves the shortcut row before allocating drawer and list space. Short terminals collapse panel decoration before hiding the selection.
- Selected row: white text, badge rendered separately (no ANSI nesting)
- Status badges: background colors (Running=green, Stopped=gray, Error=red, Connecting=yellow)
- Detailed tunnels align speeds above TX/RX totals on wide screens and stack endpoints on narrow screens, preserving both ports.
- Use `lipgloss.Width()` for ANSI-aware width calculations
- Confirmations use `ModalSpec` with a full-screen mask, scrollable body and pinned actions. Short-lived notices replace the command bar without blocking input.
- SFTP has no separate tab row; focus is shown by a highlighted Local/Remote panel title badge

### SOCKS5 (Dynamic forward)
- Supports no-auth only (method 0x00)
- Address types: IPv4 (0x01), domain (0x03), and IPv6 (0x04)
- Proper SOCKS5 error replies for unsupported commands/address types

### UDP over SSH
- Local and Remote UDP preserve datagram boundaries with a versioned frame protocol over an SSH session/TCP transport
- PeerRelay owns a UDP listener and peer/association map; TargetRelay owns one connected target socket per association
- Local UDP composes local PeerRelay + remote TargetRelay; Remote UDP composes remote PeerRelay + local TargetRelay
- Remote commands use `intun relay udp <target|listen> --address-token ...`; a compatible `intun` must be available in the remote `PATH`
- Both sides cap associations at 1024
- Associations expire after 60 seconds; stale remote close frames cannot remove recently active local mappings
- Relay readiness is part of tunnel startup, so status remains Connecting until the remote relay acknowledges Ready
- UDP payload bytes feed the existing TX/RX counters; protocol framing bytes are excluded
- Remote UDP listeners are sockets owned by the remote `intun` process; OpenSSH `GatewayPorts` and `AllowTcpForwarding` do not govern them
- Remote UDP targets see inTun's relay source address rather than the original remote peer; broadcast and multicast are not supported
- UDP-over-TCP is not suitable for latency-sensitive media, gaming, or QUIC because of TCP head-of-line blocking

### SFTP File Manager
- Entry: press `f` on Running tunnel, reuses SSH connection via sftp.Provider
- Dual-panel: left=Local, right=Remote, Tab switches focus
- Navigation: arrows, PgUp/PgDn and Home/End scroll listings and previews; Enter opens directories, Backspace returns to the parent and Ctrl+R refreshes by name.
- Operations: Sync selected file (`s`), recursive directory sync (`r` with confirm modal), rename (`n`), preview (`v`)
- Sync direction follows the active panel: Local uploads to Remote, Remote downloads to Local
- Client.Plan() inspects both single files and directories. Client.Execute() checks plan ownership and requires confirmation for recursive sync or any overwrite
- Recursive sync skips links, non-regular or unreadable entries; cancellation or session loss aborts the operation
- File commits use temporary files and no-replace installation; newly appeared destinations are never overwritten without a fresh confirmation
- Overwrites retain POSIX permission bits. New files restrict shared reads by both source permissions and destination defaults. Remote staging applies permissions to the open handle before writing.
- Rename accepts basename-only names and rejects path separators, `.` and `..`
- Both panels preview regular files only, up to 4 KiB. An incomplete UTF-8 character at the limit is omitted.
- Transfer progress is shown in a drawer; transfer results stay in a shared modal until the user confirms with Enter/Esc
- Exiting SFTP with `q`/Esc cancels active work, invalidates pending results, and closes the client asynchronously

### Cross-platform
- Username lookup: os/user.Current() with USER/LOGNAME fallback
- Forward input accepts plain ports, hostnames, IPv4, and bracketed IPv6
- Window resize: 500ms polling via golang.org/x/term.GetSize()

## Build Commands
- `make build` - Current platform
- `make all` - All architectures
- `make install` - Build and install to /usr/local/bin
- Version: `git describe --tags` injected via `-ldflags "-X main.Version=$(VERSION)"`

## Testing
- TUI tests are grouped by page. Test page behavior directly and use the root model for transitions, cancellation and terminal-size regressions.
- Mock infrastructure is isolated in internal/testutil and is not linked into the application
- `make check` runs formatting, vet, Staticcheck, race tests, a 75% total coverage gate, govulncheck, and Gitleaks scans of both Git history and the current worktree
- CI also runs protocol fuzz smoke tests and five cross-platform builds
- Optional macOS/Linux acceptance: as a non-root user with sshd and ssh-keygen in PATH, run `go test -tags=openssh -run '^TestOpenSSH$' -count=1 ./internal/platform`. It uses temporary keys and a single accepted loopback socket per sshd process.

## Testing Checklist
- [ ] Host key prompt shows correct hostname (not empty)
- [ ] Accepting unknown host key adds entry to known_hosts
- [ ] Statistics display correctly with KB/MB units, TX/RX labels
- [ ] Window resize updates layout on Windows Terminal
- [ ] Connection lost shows SSH_CONNECTION_LOST message
- [ ] Reconnect (r) works after connection failure
- [ ] Remote tunnel accepts ip:port format for both local target and remote listen
- [ ] Local UDP stays Connecting until remote relay Ready, then relays multiple local clients without mixing replies
- [ ] Remote UDP returns its bound address in Ready, isolates remote peers, and releases the remote socket on Stop
- [ ] Missing or incompatible remote `intun` produces a clear UDP_RELAY_FAILED hint
- [ ] SFTP long file lists scroll with arrows and PgUp/PgDn
- [ ] SFTP sync, recursive sync, rename, and preview work from both panels
- [ ] SFTP rename rejects path separators and parent/current directory names
- [ ] SFTP exit during transfer cancels the operation and returns to the main screen
- [ ] Global modal overlays show only the centered dialog on a full-screen mask
- [ ] Release scan has no credentials, private keys, tokens, local filesystem paths, usernames, machine names, or private host/domain names

## Known Limitations
- SOCKS5 dynamic proxy: no-auth only
- Single auth request at a time (queue-based)
- Pass host:port to the knownhosts verifier; use knownhosts.Line for the on-disk format
- Remote TCP listen requires `GatewayPorts yes` on the server for non-loopback addresses; Remote UDP has separate process-owned listener semantics described above
- One tunnel owns one protocol; offering TCP and UDP on the same numeric port requires two tunnels

## Debugging
- Set `INTUN_LOG` env var to a file path for SSH connection diagnostics
- Logs use mode 0600, rotate at 5 MiB, retain one backup, and rate-limit repeated UDP failures
- Without INTUN_LOG, all log output is discarded
