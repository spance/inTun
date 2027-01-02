# inTun roadmap

V2.0 is the baseline for the next minor releases. See the
[changelog](../CHANGELOG.md) for implemented changes. The stages below
describe release criteria, not a record of completed runs. V2.1 and V2.2
are plans, not commitments or dates.

## V2.0 release stages

The first six stages prepare the branch. They do not authorize a tag or
substitute for a successful native run on the candidate revision.

1. **Release pipeline:** separate rehearsal and tag pushes. Test each native
   executable, publish the tested bytes and verify the downloads. See the
   [release checklist](release.md).
2. **Link failures:** exercise idle, active, one-way, remote-only and jump
   failures. Require bounded detection, cleanup, reconnect and a fresh exchange;
   avoid false errors on healthy SSH. See the [test contract](acceptance.md#contract).
3. **SFTP integrity:** verify both directions under changed files, insufficient
   space, permission failures, cancellation, disconnects and process death.
   Document [commit and cleanup boundaries](design/sftp-transfer.md).
4. **Endurance:** exercise simultaneous TCP, UDP and interrupted SFTP.
   Track post-cleanup memory, goroutines and handles using the
   [mixed workload](acceptance.md#endurance).
5. **Performance:** compare socket, file, process and rendering measurements
   with the [reproducible baseline](performance.md).
6. **Release readiness:** review the bilingual docs, [V1 migration](upgrade.md),
   rollback, deployment, release notes and privacy of code and demo assets.
7. **RC:** after explicit approval, publish a prerelease, never Latest.
   Verify all five native jobs, release assets and checksums.
8. **Field trial:** test real networks, remote relay discovery, terminal input
   and rollback. Review longer endurance runs, triage feedback and retest fixes.
9. **Stable:** resolve blockers, review privacy and release notes, approve
   the final revision on main and repeat the complete release gates.
   Defer new workflows to the next minor release.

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
