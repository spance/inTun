# Product acceptance

A passing case drives the release executable via a pseudo-terminal. No scenario
imports the product's internal packages or changes the product for testing.
Results are judged on the current virtual screen and independently at a socket,
filesystem or process boundary. A match in a scrollback log is not evidence.

## Run

Use a normal, non-root account on Linux or macOS with Go as specified in
[go.mod](../go.mod), `sshd` in PATH and IPv4/IPv6 loopback. There is no need
to enable remote login, start a system daemon or configure a real account.
The combined gate also needs `ssh-keygen`, Expect, stty, Git history and
network access for the usual code checks.

| Command | Scope |
| --- | --- |
| `make e2e-smoke` | Terminal, TCP, SOCKS5, UDP and single-file transfers |
| `make e2e` | All product scenarios except soak |
| `make e2e-check` | Vet, Staticcheck and vulnerability scan for the independent test module |
| `make e2e-fault` | Trust, handshake, listener conflicts, disconnects, relay failures and SFTP cancellation |
| `make e2e-soak` | 30 cycles each of Local TCP and Remote UDP; override with `INTUN_SOAK_CYCLES` |
| `make acceptance` | Code checks, independent OpenSSH and Expect checks, then regression and soak using the same versioned build |
| `make e2e-container` | Optional Docker Compose regression, with build-time downloads and loopback-only runtime |

By default [TestMain](../tests/e2e/main_test.go) builds the CLI once in a
temporary directory. To check a specific artifact, set `INTUN_E2E_BIN` to
its absolute path. To rerun just one case or capture structured results:

```sh
INTUN_E2E_BIN="$PWD/bin/intun" make e2e-fault
go test -C tests/e2e -count=1 -v -run '^TestSFTPCancel$/^Upload$' .
go test -C tests/e2e -count=1 -json -skip '^TestSoak$' .
```

Go test caching is deliberately disabled. A timeout, failed observation or
unexpected exit fails the run; do not accept a retry as proof of a fix.
The failure log includes recent expectations with timings and the last
virtual screen. Input bytes are not logged. Review diagnostics for local
details before sharing. CI adds per-group results and times to the job summary
without uploading SSH directories, screenshots or raw terminal recordings.

## Contract

| Group | Trigger through the UI | Independent evidence |
| --- | --- | --- |
| Terminal | Start, help, resize, navigate, cancel or quit | Active screen cells and child exit status |
| Wizard | Select/filter an alias, enter addresses, reopen after restart | Correct route, persisted defaults only after readiness |
| Authentication | Unknown/changed key, password, cancelled or delayed challenge | Temporary known_hosts, accepted sessions and port ownership |
| TCP | Local, remote, dynamic, concurrent clients | Response bytes, listener side, traffic and release on stop |
| UDP | Local/remote relay, multiple peers and failure before Ready | Actual relay subprocess, distinct datagrams and socket release |
| File browser | Both directions, directories, existing files, preview and rename | Contents, modes, skipped entries and absence of staging files |
| Faults | Hold a handshake, reject or drop a connection, occupy a port | Ordered states, no premature Running, recovery and cleanup |
| Soak | Repeat a complete run/stop cycle under load | Real round trips throughout; sockets reusable after every cycle |

Use only disposable keys, loopback endpoints and synthetic content. Never
supply personal SSH profiles, real passwords or production servers. The
fixture's SSH account is the local unprivileged test user. Server-side SFTP
starts in a scratch directory; this is not an OS sandbox. Use the container
runner for an isolated runtime. Only build and run trusted revisions.

## How it works

- [Terminal](../tests/e2e/internal/terminal) connects a real PTY to a VT
  emulator. [Pages](../tests/e2e/internal/pages) send keys and wait for
  visible transitions, not fixed delays. Holding a handshake or relay
  startup makes the Connecting state observable before a success or failure.
- [Lab](../tests/e2e/internal/lab) creates private working directories, HOME,
  keys and profiles per case. TCP, SOCKS5, ProxyJump and SFTP use a one-shot
  `sshd -i` per accepted socket with a forced internal SFTP command. Only its
  generated public key is authorized. StrictModes is off on that disposable
  process because the scratch directory may be below a shared temporary
  directory. System SSH settings are not modified.
- Password and UDP scenarios use a Go SSH server that restricts exec requests
  to the two loopback relay commands. It launches the actual binary, never a
  shell. This checks both protocol roles, not the PATH on a deployed server.
  The SFTP cancellation cases pause an encrypted stream mid-transfer,
  leave the browser, then resume it and verify the previous file and cleanup.
- [Probes](../tests/e2e/internal/probe) compare HTTP response bytes and
  datagram boundaries, exercise independent peers and rebind released ports.
  Linux also tests 32 KiB UDP payloads; macOS commonly limits send size to
  less than that. Soak checks the SSH socket count after every stop.

## Release evidence

Linux CI runs the regression suite with the race detector on the harness.
macOS runs smoke. The tag workflow requires `make acceptance` before the
release job. The product race and coverage checks are separate from the
black-box run. A passing gate is not a certification of all environments:
manually verify Windows Terminal input/resize, physical terminal glyphs and
color, real agent or hardware-backed authentication, and deployment-specific
SSH policies and relay discovery on the release candidates.
