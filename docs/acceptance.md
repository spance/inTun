# Product acceptance

A passing case drives the release executable via a pseudo-terminal. No scenario
imports the product's internal packages or changes the product for testing.
Results are judged on the current virtual screen and independently at a socket,
filesystem or process boundary. A match in a scrollback log is not evidence.

## Native Windows

From the repository root in PowerShell, use a Windows Go installation
matching [go.mod](../go.mod), ConPTY (for example on Windows 11), a local
NTFS temporary directory and IPv4/IPv6 loopback. No WSL, Docker, administrator
rights, OpenSSH service or personal credentials are needed.

```powershell
.\scripts\acceptance.ps1                         # Vet both modules, unit tests, all scenarios and soak
.\scripts\acceptance.ps1 -Run '^TestWindows'     # Only Windows-specific scenarios
.\scripts\acceptance.ps1 -E2EOnly                # All executable scenarios, including soak
.\scripts\acceptance.ps1 -Run '^TestSOCKS$/^IPv6$'  # Isolate IPv6 forwarding
.\scripts\acceptance.ps1 -Endurance 30m          # Mixed workload; also 2h or 8h
.\scripts\acceptance.ps1 -Performance            # Socket, file and directory measurements
```

The script checks both the host and target Go OS. If your execution policy
does not allow scripts, run the executable suite directly with Windows Go:

```powershell
go test -C tests/e2e -mod=readonly -count=1 -timeout=12m -v .
```

The suite builds and starts `intun.exe` in a real Windows pseudoconsole,
drives keys and resizes, and checks network traffic, files and process exit.
To test an existing build, set `$env:INTUN_E2E_BIN` to its absolute path
before running the suite. Clear it with `Remove-Item Env:INTUN_E2E_BIN`.
Running the Linux suite in WSL or cross-compiling alone does not exercise
these APIs.

## Linux and macOS

Use a normal, non-root account on Linux or macOS with Go as specified in
[go.mod](../go.mod), `sshd` in PATH and IPv4/IPv6 loopback. There is no need
to enable remote login, start a system daemon or configure a real account.
The combined gate also needs `ssh-keygen`, Expect, stty, Git history and
network access for the usual code checks.

| Command | Scope |
| --- | --- |
| `make e2e-smoke` | Terminal, TCP, SOCKS5, UDP and single-file transfers |
| `make e2e` | Product regression excluding soak and opt-in measurements |
| `make e2e-check` | Harness tests, vet, Staticcheck and vulnerability scan for the independent test module |
| `make e2e-fault` | Trust, handshake, listener conflicts, disconnects, relay failures and SFTP cancellation |
| `make e2e-soak` | 30 cycles each of Local TCP and Remote UDP; override with `INTUN_SOAK_CYCLES` |
| `make acceptance` | Code checks, independent OpenSSH and Expect checks, then regression and soak using the same versioned build |
| `make verify-binary INTUN_E2E_BIN="$PWD/bin/intun"` | OpenSSH, Expect, regression and soak without rebuilding the supplied executable |
| `make endurance DURATION=30m` | Opt-in mixed workload with resource checks; use `2h` or `8h` for longer runs |
| `make perf` | Opt-in TCP, UDP and SFTP [performance and volume scenarios](performance.md) |
| `make e2e-container` | Optional Docker Compose regression, with build-time downloads and loopback-only runtime |

By default [TestMain](../tests/e2e/main_test.go) builds the CLI once in a
temporary directory. To check a specific artifact, set `INTUN_E2E_BIN` to
its absolute path. To rerun just one case or capture structured results:

```sh
INTUN_E2E_BIN="$PWD/bin/intun" make e2e-fault
go test -C tests/e2e -count=1 -v -run '^TestSFTPCancel$/^Upload$' .
go test -C tests/e2e -count=1 -json -skip '^TestSoak$' .
```

## Endurance

Run the 30-minute profile for development, 2 hours on a frozen RC build
and 8 hours for overnight qualification. These runs are separate from
the fast restart soak. Keep the host awake. Unix measurements need `ps`
and either Linux procfs or macOS `lsof`; Windows uses PowerShell process
counters. The harness sets `INTUN_LOG` in the disposable workspace and
`INTUN_LOG_RESOURCES=1` for periodic goroutine counts. Normal use does
not start this sampler.

In one CLI process, each [cycle](../tests/e2e/endurance_test.go) starts
Local TCP and Remote UDP through separate SSH endpoints, interrupts an SFTP
download during staging and checks the original file. The other tunnel must
keep working. Recover with `r`, exercise both tunnels, stop and delete them,
verify the listener addresses are reusable and check for zero lab sessions.

The target cadence is about one minute per cycle. Sample the **child**
after cleanup, excluding the first cycle. Compare the first and last three
remaining samples (smaller disjoint windows on short checks). The test fails
if mean growth exceeds 32 MiB RSS, four goroutines or four descriptors /
Windows handles. CPU time is diagnostic, not a threshold. Review the trend
as well as the exit code; a pass is not proof that no slower leak exists.

## Reading results

Go test caching is deliberately disabled. A timeout, failed observation or
unexpected exit fails the run; do not accept a retry as proof of a fix.
The failure log includes recent expectations with timings and the last
virtual screen. Input bytes are not logged. Review diagnostics for local
details before sharing. CI adds per-group results and times to the job summary
without uploading SSH directories, screenshots or raw terminal recordings.

### SOCKS5 IPv6

`TestSOCKS/IPv6` binds a local `[::1]` HTTP server, checks a direct echo,
then repeats the request through inTun and SSH. It needs IPv6 loopback,
not public IPv6 connectivity.

- **PASS**: both paths returned the expected bytes.
- **SKIP**: IPv6 loopback was unavailable, or Windows specifically denied
  the test process's direct `ConnectEx` to `::1` (`BLOCKED`, Winsock 10013).
  Inspect the subtest, not the parent group's PASS: IPv6 forwarding was
  **not tested**. Set
  `$env:INTUN_E2E_REQUIRE_IPV6 = '1'` in PowerShell to require IPv6 locally.
  CI, release workflows and `make acceptance` always require it.
- **FAIL**: check whether the direct probe succeeded. Other permission errors,
  timeouts, refused connections and incorrect responses fail the probe.
  After the direct probe succeeds, any proxy failure fails the test. For
  embedded SSH, look for `last SSH server diagnostic` for the peer's
  rejection reason; a SOCKS status alone cannot identify the OS error.

For `BLOCKED`, the listener opened but Windows denied the connection from
the Go test process, not from `intun.exe`. This does not identify which
policy denied access. If filtering audits are available, check Windows
Security [event 5157](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-5157)
at the test time for the application, `::1` and the temporary destination
port in the error. A missing event is inconclusive. Keep event details
private and leave security controls enabled.

To compare with a separate process, run this loopback-only PowerShell check.
It opens its own temporary listener; the test's old port is already closed.

```powershell
$ip = [Net.IPAddress]::IPv6Loopback
$listener = [Net.Sockets.TcpListener]::new($ip, 0)
$client = [Net.Sockets.TcpClient]::new($ip.AddressFamily)
try {
    $listener.Start()
    $client.Connect($ip, $listener.LocalEndpoint.Port)
    'PowerShell IPv6 loopback connected'
} finally {
    $client.Dispose()
    $listener.Stop()
}
```

## Contract

| Group | Trigger through the UI | Independent evidence |
| --- | --- | --- |
| Terminal | Start, help, resize, navigate, cancel or quit | Active screen cells and child exit status |
| Wizard | Select/filter an alias, enter addresses, reopen after restart | Correct route, persisted defaults only after readiness |
| Authentication | Unknown/changed key, password, cancelled or delayed challenge | Temporary known_hosts, accepted sessions and port ownership |
| TCP | Local, remote, dynamic, concurrent clients | Response bytes, listener side, traffic and release on stop |
| UDP | Local/remote relay, multiple peers and failure before Ready | Actual relay subprocess, distinct datagrams and socket release |
| File browser | Both directions, directories, existing files, preview and rename | Contents, modes, skipped entries and absence of staging files |
| Windows | Named-pipe agent, Unicode paths, DOS device names, locked files and links | Agent-only authentication, exact bytes, original preserved on sharing violation, skipped entries and no temporary files |
| Faults | Hold a handshake, reject or drop a connection, occupy a port | Ordered states, no premature Running, recovery and cleanup |
| Silent loss | Drop both directions, just upstream or just downstream without closing the SSH sockets | Timeout visible within 8 s for the exercised Local TCP/UDP, SOCKS and jump cases; 40 s for idle and remote-only traffic. Check cleanup, manual reconnect and a new round trip |
| Healthy transport | Pause the stream briefly, refuse a TCP target or delay a UDP reply | No tunnel error; a successful exchange on the same listener without reconnecting |
| Transfer conflicts | Change a source or destination during confirmation, cancel, lose SSH or kill the CLI while staging | Both directions preserve the previous or competing file. A recursive conflict skips only the affected entry |
| Soak | Repeat a complete run/stop cycle under load | Real round trips throughout; sockets reusable after every cycle |

Use only disposable keys, loopback endpoints and synthetic content. Never
supply personal SSH profiles, real passwords or production servers. The
OpenSSH fixture uses the local unprivileged test user. Server-side SFTP
starts in a scratch directory; this is not an OS sandbox. Use the container
runner for an isolated runtime. Only build and run trusted revisions.

## How it works

- [Terminal](../tests/e2e/internal/terminal) connects a Unix PTY or Windows ConPTY to a VT
  emulator. [Pages](../tests/e2e/internal/pages) send keys and wait for
  visible transitions, not fixed delays. Holding a handshake or relay
  startup makes the Connecting state observable before a success or failure.
- [Lab](../tests/e2e/internal/lab) creates private working directories, HOME,
  keys and profiles per case. On Unix, TCP, SOCKS5, ProxyJump and SFTP use a one-shot
  `sshd -i` per accepted socket with a forced internal SFTP command. Only its
  generated public key is authorized. StrictModes is off on that disposable
  process because the scratch directory may be below a shared temporary
  directory. System SSH settings are not modified.
- Windows redirects USERPROFILE, APPDATA and temporary files into the test
  workspace. An embedded loopback SSH/SFTP peer accepts the generated key
  and restricts forwarding by direction. It does not test the Microsoft
  OpenSSH service. On Unix, set `INTUN_E2E_SSH=embedded` to exercise this
  same peer without replacing the Unix terminal or filesystem.
- Windows exercises real byte-range locks and sharing rules rather than
  POSIX permission bits. When symlink creation needs a privilege, directory
  junctions provide the cyclic, broken and ordinary link fixtures.
- Password and UDP scenarios use a Go SSH server that restricts exec requests
  to the two loopback relay commands. It launches the actual binary, never a
  shell. This checks both protocol roles, not the PATH on a deployed server.
  Cancellation cases pause an encrypted stream mid-transfer, leave the
  browser, then resume it and check staging cleanup. Abrupt death or lost
  remote access can prevent cleanup; check the original and report leftovers
  separately. [Disk-full tests](../internal/sftp/commit_fault_test.go) inject
  failures at write, local flush and close instead of exhausting a real filesystem.
- [Probes](../tests/e2e/internal/probe) compare HTTP response bytes and
  datagram boundaries, exercise independent peers and rebind released ports.
  Linux and Windows also test 32 KiB UDP payloads; macOS commonly limits send size to
  less than that. Soak checks the SSH socket count after every stop.

## Release evidence

Linux CI runs the regression suite with the race detector on the harness.
macOS runs smoke. Windows runs the full PowerShell suite including soak.
The separate [release workflow](../.github/workflows/release.yml) runs
code checks and tests each versioned executable on the matching OS and CPU
before packaging it. See the [release checklist](release.md) for rehearsal,
download verification and manual gates. Do not use an ordinary CI pass as
evidence that all five release binaries were exercised.

ConPTY does not verify Windows Terminal's GUI: manually
check physical keys, IME, glyphs and colors, hardware-backed authentication,
and deployment-specific SSH policies and relay discovery.
