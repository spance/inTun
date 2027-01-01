# Testing

| Check | Command | What it exercises |
| --- | --- | --- |
| Fast | `go test ./...` | Deterministic unit and loopback tests |
| UI | `go test ./internal/tui/...` | Page logic, input focus, layout and visual fixtures |
| Concurrency | `make race` | Concurrent callbacks, cancellation and publication |
| Coverage | `make coverage` | Per-area statement coverage including cross-package callers; 85% minimum overall |
| Race and coverage | `make race-coverage` | Run both checks in the same test pass, as in CI |
| Terminal | `make terminal-test` | Interactive binary in an Expect PTY on macOS or Linux |
| SSH | `make openssh-test` | Real loopback sshd with temporary keys |
| Product | `make e2e-smoke`, `make e2e` | Black-box PTY, network and filesystem checks |
| Native Windows | `.\scripts\acceptance.ps1` | PowerShell: vet, native tests, ConPTY, named pipes, file sharing, regression and soak |
| Recovery | `make e2e-fault`, `make e2e-soak` | Controlled interruptions and repeated restarts |
| Endurance | `make endurance DURATION=30m` | Mixed traffic, SFTP interruptions, recovery and resource trends |
| Measurements | `make perf` | Executable [performance baseline](performance.md), socket and file integrity |
| Benchmarks | `make bench` | Time and allocations without running unit tests |
| Local gate | `make check` | Formatting, vet, Staticcheck, race, coverage, vulnerability and secret checks |
| Unix release gate | `make acceptance` | Local gate, OpenSSH, terminal, product regression and soak |
| Packaging | `bash scripts/release-test.sh` | Offline tests of tag rules, artifact identity, prerelease flags and failed downloads |

The [acceptance guide](acceptance.md) covers prerequisites, reruns, CI, and
the limits of a loopback lab. Its separate Go module keeps black-box test
dependencies out of builds and out of the unit-test coverage denominator.

The terminal check requires Expect and stty. It uses a disposable home and a
closed loopback port. The OpenSSH test needs a non-root account, sshd and
ssh-keygen in PATH on macOS or Linux. Neither check needs credentials for an
existing server.

## Visual regressions

Run `go test ./internal/tui -run '^TestVisual$'`. The fixtures use synthetic
snapshots, fixed metadata and visible line numbers. ANSI styling is tested
separately; changes to line breaks and column positions must remain reviewable.
After an intentional redesign, run
`go test ./internal/tui -run '^TestVisual$' -update-golden` and inspect the
diff in [testdata](../internal/tui/testdata) before accepting it. Do not
regenerate fixtures just to make a failure disappear.

## Protocol and performance

For a short local fuzz pass:

```sh
go test ./internal/udprelay -run='^$' -fuzz=FuzzFrameRoundTrip -fuzztime=5s
go test ./internal/platform -run='^$' -fuzz=FuzzReadSOCKSHost -fuzztime=5s
```

For comparisons, run the same benchmark at least five times on the same
machine and Go version, with a stable GOMAXPROCS. Compare ns/op, B/op and
allocs/op, and separate startup costs from steady state. An isolated render
benchmark is not a measure of SSH throughput. Use `-benchtime=1x` only to
verify fixtures. CI also builds five release targets and runs native tests.
