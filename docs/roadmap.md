# inTun roadmap

**Current stage: V2.0 pre-release (RC).** The feature set is frozen for
stabilization. These are release criteria and plans, not shipped features or
dates. See the [changelog](../CHANGELOG.md) for implemented changes.

## V2.0 RC: prove reliability

- **Link failures:** exercise an established SSH session that stops passing
  traffic without closing its socket. Check the visible cause, time to error,
  cleanup and manual recovery for TCP and UDP. Include idle and busy tunnels,
  one-way stalls, short interruptions and ProxyJump. Distinguish a lost SSH
  transport from a target that refuses connections or simply sends no reply.
- **Endurance:** extend the existing restart [soak](acceptance.md) with an
  opt-in long run covering simultaneous forwards, interrupted SFTP transfers
  and repeated network loss. Track memory, goroutine and descriptor/handle
  trends after cleanup, not just successful requests.
- **Performance:** record reproducible baselines for throughput, CPU, memory
  and TUI rendering with representative tunnel counts before optimizing.
- **Release pipeline:** mark RC builds as prereleases, never Latest. Test the
  actual versioned binaries on matching native runners using `INTUN_E2E_BIN`;
  checksum and publish those same artifacts without rebuilding them.
- **Upgrade notes:** document V1 differences, SSH configuration and history,
  compatible remote UDP relay deployment and rollback.

## V2.0: stable release

Review RC findings and rerun the [release gates](acceptance.md) on the
candidate, including native Windows, macOS and Linux checks. Resolve blockers,
review privacy and release notes, and verify published checksums. Defer new
workflows to the next minor release.

## V2.1: recurring work and recovery

- Named presets and workspaces: save several mappings per host, edit, copy
  and start or stop a group. Preflight bind conflicts and show partial
  failures. Keep [one protocol per forward](decisions/001-forward-model.md);
  resolve SSH profiles at startup and never store credentials in presets.
- Optional reconnect for transient failures with bounded backoff, jitter,
  countdown and cancellation. Stop and Delete win. Do not retry failed
  authentication, host key changes or bind conflicts. Never replay payloads
  or silently resume file writes.
- Per-tunnel diagnostics: separate SSH, listener, relay and target failures.
  Show the last successful probe, recent failure time and counts without
  logging private traffic. Keep nonfatal events bounded and rate-limited.

## V2.2: SFTP workflows

Add filtering, multi-select, batch transfer and an incremental sync preview
showing new, changed, unchanged and skipped entries. Preserve explicit
overwrite approval, [atomic file installation](decisions/003-atomic-transfer.md)
and non-regular file exclusions. Do not delete unmatched files by default.
