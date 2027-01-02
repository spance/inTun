# inTun

[English](README.md) | [简体中文](README_CN.md)

Interactive SSH Tunnel - A cross-platform SSH tunnel manager with a rich TUI interface, written in pure Go.

[![Go Version](https://img.shields.io/badge/go-1.26.12%2B-blue)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

## Preview

![V2 tunnel status, SFTP transfer and mapping wizard with example data](docs/assets/intun-preview.webp)

## Features

- **TCP and UDP Forwarding**: Local and Remote TCP/UDP forwarding, plus a Dynamic SOCKS5 TCP proxy (-D)
- **Pure Go SSH**: No external dependencies on ssh/plink, fully cross-platform
- **Real-time Monitoring**: Live upload/download statistics (TX/RX), transfer speeds, and latency
- **OpenSSH Configuration**: Resolves aliases, wildcards, `Include`, multiple identities, `IdentityAgent`, `IdentitiesOnly`, and `ProxyJump`
- **Host Discovery**: Search aliases, addresses, users, and `#!! GroupLabels`; direct `user@host:port` entry works without a config file
- **Interactive Host Key Verification**: Review unknown fingerprints before connecting. inTun rechecks `known_hosts` before saving an approved key and rejects conflicting keys.
- **Complete Authentication Flow**: SSH agent, unencrypted/encrypted private keys, password, and keyboard-interactive prompts
- **Connection Health**: SSH/TCP keepalive with a visible failure reason and manual reconnect (`r`)
- **Remote Tunnel LAN Targets**: Supports `ip:port` format for both local target and remote listen address
- **Safe SFTP Manager**: Responsive local/remote browser with atomic file replacement, one-pass directory plans, non-regular-file skipping, cancellation, and explicit overwrite confirmation
- **Keyboard-driven Interface**: Efficient navigation and control via shortcuts

## Installation

### From Source

```bash
git clone https://github.com/spance/intun.git
cd intun
```

**Windows (PowerShell)**: use Windows Go to build only `bin\intun.exe`. No Make or WSL is required.

```powershell
.\scripts\build.ps1
.\bin\intun.exe
```

**macOS / Linux**:

```bash
make build

# Or cross-compile for all platforms
make all
```

### Install to System (macOS / Linux)

```bash
make install    # Builds and copies to /usr/local/bin/
```

### Prebuilt Binaries

Choose a build for your OS and CPU from the [latest stable release](https://github.com/spance/intun/releases/latest).
Verify it against `checksums-sha256.txt` before installing. Run `intun --version`
or press `?` on the tunnel list to see the full version. [What's new in V2](CHANGELOG.md).

**Upgrading from V1?** Keep the previous binary and back up any tunnel history.
TCP and SFTP do not require inTun on the server. For UDP, install the matching
binary in the remote account's non-interactive `PATH`.
See [upgrade, deployment and rollback](docs/upgrade.md).

## Usage

Launch intun:

```bash
./bin/intun
```

### Creating Tunnels

1. Press `c` to create a new tunnel
2. Select or filter a host from `~/.ssh/config`, or press `m` to enter `user@host:port` directly
3. Choose tunnel type:
   - **Local TCP**: Forward a local TCP port to a remote service
   - **Local UDP**: Relay local UDP datagrams to a remote UDP service through SSH
   - **Remote TCP**: Forward a remote TCP port to a local service (supports LAN targets)
   - **Remote UDP**: Expose a remote UDP port and relay datagrams to a local UDP service
   - **Dynamic TCP**: Create a SOCKS5 TCP proxy
4. Confirm or edit the listen and target addresses (Dynamic TCP uses a single port).

After a tunnel reaches **Running**, inTun remembers its addresses for that SSH profile and tunnel type. The next time you select the profile, inTun highlights the last successful type and fills each address from that type's saved configuration. Press `Enter` to reuse a value or `Ctrl+U` to clear it. Non-loopback Remote UDP binds still ask for confirmation.

Defaults survive app restarts and are stored under `intun/tunnel-history` in the OS user configuration directory. Remove that directory with inTun closed to clear all saved defaults.

### Protocol Model

Each tunnel has one direction and one protocol. TCP and UDP tunnels are independent and can run at the same time. Separate TCP and UDP tunnels may use the same numeric port because the operating system maintains distinct TCP and UDP socket namespaces.

| Tunnel Type | Listener / Peer Side | Target Side |
|-------------|----------------------|-------------|
| Local TCP | Local TCP listener | Remote TCP service |
| Local UDP | Local UDP peers | Remote UDP service |
| Remote TCP | Remote TCP listener | Local TCP service |
| Remote UDP | Remote UDP peers | Local UDP service |
| Dynamic TCP | Local SOCKS5 listener | Remote TCP destinations |

UDP forwarding uses a framed datagram protocol over an SSH session. A compatible `intun` binary must be installed in `PATH` on the remote host. Because the SSH transport runs over TCP, it preserves datagram boundaries but is subject to TCP head-of-line blocking; it is intended for DNS, monitoring, and control traffic rather than latency-sensitive media, gaming, or QUIC.

Remote UDP ports entered without an address bind to `127.0.0.1`. An explicit non-loopback bind such as `0.0.0.0:5353` exposes the relay according to the remote account permissions and host firewall. The UDP listener is owned by the remote `intun` process, so OpenSSH `GatewayPorts` and `AllowTcpForwarding` do not control that socket.

Remote UDP behaves like a stateful relay: each remote source gets an isolated local UDP socket, but the local target sees inTun's local source address rather than the original remote peer address. Broadcast and multicast forwarding are not supported.

### Keyboard Shortcuts

Press `?` while browsing to see the actions available on the current screen. Use `Esc` to close help. In a short terminal, scroll long dialogs with the arrow keys or `PgUp` / `PgDn`; the confirmation keys stay visible.

Main screen:

| Key | Action |
|-----|--------|
| `c` | Create new tunnel |
| `r` | Reconnect failed tunnel |
| `s` | Stop/Start selected tunnel |
| `d` | Delete selected tunnel |
| `f` | Open SFTP file manager for a running tunnel |
| `Tab` | Toggle detailed and compact tunnel views without changing the selection |
| `↑↓` / `PgUp` / `PgDn` / `Home` / `End` | Navigate tunnels by row, page or list boundary |
| `q` / `e` | Exit |

Host selection:

| Key | Action |
|-----|--------|
| `/` | Filter by alias, host, user, or label |
| `m` | Enter a host manually |
| `↑↓` / `PgUp` / `PgDn` | Navigate matches |
| `Enter` | Select |

SFTP screen:

| Key | Action |
|-----|--------|
| `Tab` | Switch local/remote panel |
| `↑↓` / `PgUp` / `PgDn` / `Home` / `End` | Navigate files or scroll the preview |
| `Enter` | Open directory or parent |
| `Backspace` | Return to the parent and select the directory just left |
| `Ctrl+R` | Refresh listings and retain selections by name |
| `s` | Sync selected file in the active panel's direction |
| `r` | Recursively sync selected directory after confirmation |
| `n` | Rename selected item; `Ctrl+U` clears the name, and paste is supported |
| `v` | Preview up to 4 KiB of a regular file (no symlinks or special files) |
| `q` / `Esc` | Close preview or exit SFTP |
| `Enter` / `Esc` | Acknowledge transfer result notices |

Sync uploads from **Local** and downloads from **Remote**. Confirm every directory sync and any file overwrite. A new conflict or a detected change to a planned file stops a single-file transfer or is skipped in a directory sync. Review the affected paths before retrying. [What gets checked](docs/design/sftp-transfer.md).

Directory sync skips symbolic links, special files and inaccessible entries, then reports the skips. Cancelling or losing the session stops the transfer. Files already committed remain in place; a partially copied file does not replace its destination.

On POSIX filesystems, replacement preserves the destination's read, write and execute bits. New files do not grant group or other read access unless both the source and destination defaults allow it. If the server cannot apply the required permissions, the transfer of that file stops and the original stays intact.

### Requirements

- Go 1.26.12+ to build from source
- SSH agent, SSH key, or password authentication
- SSH config file at `~/.ssh/config` (optional, for host discovery)
- SSH server with SFTP subsystem enabled (only required for the SFTP manager)
- Compatible `intun` binary in the remote `PATH` (required for UDP forwarding)

## Configuration

intun reads your existing `~/.ssh/config`:

```ssh
Host myserver
    Hostname example.com
    User user
    Port 2222
    IdentityFile ~/.ssh/my_key
    #!! GroupLabels production web
```

Supported fields:
- `Host` - Alias
- `Hostname` - Actual host address
- `User` - Username
- `Port` - Port (default 22)
- `IdentityFile` - Private key path
- `IdentityAgent` / `IdentitiesOnly` - SSH agent and identity selection
- `ProxyJump` - One or more comma-separated jump hosts
- `Include` and wildcard `Host` defaults
- `#!! GroupLabels` - Tags for filtering (displayed as gold labels)

## Technical Details

- **UI Framework**: Bubble Tea v2 and Bubbles v2 state components
- **SSH Library**: [golang.org/x/crypto/ssh](https://pkg.go.dev/golang.org/x/crypto/ssh)
- **SFTP Library**: [github.com/pkg/sftp](https://github.com/pkg/sftp)
- **Styling**: Lip Gloss v2 with responsive wide/compact layouts
- **Forward Model**: One direction/protocol specification per tunnel, dispatched to independent TCP or UDP implementations
- **UDP Relay**: Versioned, length-delimited UDP frames multiplexed through an SSH session, with per-client associations and idle cleanup
- **UDP Roles**: `PeerRelay` owns the listener and peer associations; `TargetRelay` owns one target socket per association. Local and Remote modes swap which side runs each role
- **Statistics**: Sample rates every second. TX/RX totals include the final sample on disconnect and carry over across reconnects.
- **SSH health**: Measure RTT at startup, then probe every 30 seconds. Outbound traffic with no incoming SSH data can trigger an [earlier check](docs/troubleshooting.md#silent-network-loss).
- **TUI Architecture**: Domain state groups, typed asynchronous commands, stale-result IDs, visible-row rendering, and acknowledged modal results
- **SFTP Safety**: Atomic temporary-file replacement, path-scoped overwrite approval, no-replace rename, session-bound immutable sync plans, and context-aware cancellation

## Development

[Roadmap](docs/roadmap.md) · [Architecture](docs/architecture.md) · [Development](docs/development.md) · [Testing](docs/testing.md) · [Acceptance](docs/acceptance.md) · [Troubleshooting](docs/troubleshooting.md)

[Contributing](CONTRIBUTING.md) · [Release notes](CHANGELOG.md) · [Reporting security issues](SECURITY.md)

```bash
# Build for current platform
make build

# Run tests
make test

# Optional: local OpenSSH round trips on macOS/Linux (non-root, sshd and ssh-keygen in PATH)
go test -tags=openssh -run '^TestOpenSSH$' -count=1 ./internal/platform

# Code checks: formatting, vet, Staticcheck, race tests, 85% coverage, vulnerabilities, secret history
make check

# Drive the actual executable in a PTY (macOS/Linux, non-root, sshd)
make e2e-smoke
make e2e

# Release gate: code checks, OpenSSH, terminal, regression and soak
make acceptance

# Optional: mixed-workload endurance and performance measurements
make endurance DURATION=30m
make perf

# Run with version injection
VERSION=$(git describe --tags)
go build -ldflags "-X main.Version=$VERSION" ./cmd/intun

# Cross-compile
make all    # All architectures
```

On native Windows, run the [acceptance suite](docs/acceptance.md#native-windows) from PowerShell with Windows Go. It drives `intun.exe` through ConPTY, including SSH agent named pipes, file locking and repeated tunnel restarts. No WSL or system sshd is required.

```powershell
.\scripts\acceptance.ps1
```

### Release hygiene

Before publishing a release, run the test suite and scan tracked files for sensitive material. Treat credentials, private keys, tokens, local filesystem paths, usernames, machine names, and private host/domain names as release blockers. Keep examples anonymized with placeholders such as `example.com`, `/path/to/project`, and `user`.

### Debugging

Set `INTUN_LOG` to enable diagnostics. Logs are created with mode `0600`, rotate at 5 MiB, and keep one backup:

```bash
INTUN_LOG=/tmp/intun.log ./bin/intun
```

## License

MIT License - see [LICENSE](LICENSE) for details.
