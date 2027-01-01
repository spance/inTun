# V2 performance baseline

These are local **comparison points**, not release thresholds or WAN
predictions. Measurements are from a pre-RC macOS arm64 worktree with
Go 1.26.12. The product scenarios used a stripped `make build` executable,
loopback OpenSSH for TCP/SFTP, the loopback relay fixture for UDP and a
real PTY. Other local validation was running. Use the same build flags,
platform, load and payload sizes for comparisons.

## Executable

```sh
make build
INTUN_E2E_BIN="$PWD/bin/intun" make perf
```

Windows: set `$env:INTUN_E2E_BIN` to the absolute Windows executable path
and run `.\scripts\acceptance.ps1 -Performance`. Without an explicit path
the suite builds a temporary binary. See [acceptance](acceptance.md) for
native dependencies.

| Workload | Direct | Local forward |
| --- | ---: | ---: |
| TCP, 8 MiB one way, established stream | 4161.79 MiB/s | 1120.51 MiB/s |
| UDP, 256 serial 1200-byte echoes | 38.35 MiB/s | 12.72 MiB/s |
| UDP RTT p50 / p95 | 29.6 / 78.0 us | 90.1 / 107.7 us |

[Socket timings](../tests/e2e/performance_test.go) use five passes, median
elapsed time and verified payloads. UDP counts request bytes once, with one
request in flight; RTT percentiles span 1280 replies. This is not saturated
UDP throughput. The CLI process used 50 ms CPU over five idle seconds
(22592 KiB RSS), then 20 ms CPU across the TCP measurement window
(22624 KiB RSS). These are coarse OS counters, excluding the test driver,
sshd and remote relay. A short window can read zero on some platforms.

| SFTP | Upload | Download |
| --- | ---: | ---: |
| 4 MiB overwrite, median | 32.5 ms | 34.1 ms |
| 16 MiB overwrite, median | 51.0 ms | 66.2 ms |
| 128 files, plan + execute | 17 + 148 ms | 84 + 632 ms |
| 512 files, plan + execute | 17 + 481 ms | 166 + 2449 ms |

[File timings](../tests/e2e/volume_test.go) include terminal updates. Each
overwrite runs five times, from approval to visible result, changing and
checking the bytes every time. Directory figures are single runs with 1 KiB
files across eight subdirectories. Change `INTUN_E2E_FILE_MIB` (1..128)
or `INTUN_E2E_SMALL_FILES` (1..10000) explicitly for larger workloads.
Plan for temporary disk space and repeated writes. The default test does not
fill the disk; short writes, flush and close failures are injected separately
in [staging tests](../internal/sftp/commit_fault_test.go).

## Terminal rendering

```sh
GOMAXPROCS=2 go test ./internal/tui -run '^$' \
  -bench '^(BenchmarkTunnelView|BenchmarkLargeListRender)$' \
  -benchmem -benchtime=200ms -count=5
```

An allocation profile pointed to a second layout of already bounded rows.
The list now renders the visible slice once. Each pair is the median before
and after removing that redundant viewport pass, not a comparison with V1.

| Fixture | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| View, 1 | 250048 / 180730 | 156890 / 122834 | 4333 / 2416 |
| View, 10 | 714050 / 434252 | 411657 / 256685 | 14222 / 6874 |
| View, 100 | 708076 / 437671 | 438079 / 282261 | 14224 / 6876 |
| List, 1000 | 800102 / 459725 | 388679 / 215192 | 16947 / 7798 |
| List, 10000 | 841031 / 511190 | 392867 / 217654 | 16948 / 7798 |

The [view fixture](../internal/tui/view_benchmark_test.go) renders the
120x32 root view. The 120x30 list fixture reuses a fixed frame to isolate
rendering; it does not measure collecting 10000 live SSH snapshots.
Recheck visual fixtures and resizing before accepting a speedup.
