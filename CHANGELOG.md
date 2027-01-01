# Changelog

## Unreleased (V2)

- Separate SSH transport, session contracts, tunnel lifecycle and monitoring.
  A tunnel becomes Running only when the forward is ready.
- Add independent Local and Remote UDP forwarding through a compatible remote
  inTun relay. TCP forwarding does not require this relay.
- Remember successful mappings by SSH profile and forward mode.
- Add SFTP preflight plans, explicit overwrite approval, atomic replacement,
  permission handling and reports for skipped entries.
- Add detailed and compact tunnel views, contextual help, responsive SFTP
  listings and scrollable confirmations.
- Preview mappings while editing, highlight host matches and ports, show
  connection elapsed time and distinguish idle traffic from missing samples.
- Adapt SFTP shortcuts to the selection and show transfer direction, copied
  files, skipped entries and failures in acknowledged result dialogs.
- Let cancelled SFTP transfers clean up staged files before closing the driver.
- Recheck planned file size, modification time and permissions. Refuse to
  replace a visibly changed or missing overwrite target, including edits
  detected after copying but before installation.
- Align RTT with status, keep both ports visible on narrow screens and
  avoid a second layout pass over already visible tunnel rows.
- Report remote UDP bind failures separately from a missing relay.
- Reduce routine SSH probes to once every 30 seconds. Check sooner when
  outbound traffic stalls and preserve the timeout cause during shutdown.
- Exercise the binary with terminal, OpenSSH, UDP, SFTP and recovery scenarios
  before publishing a release.
- Add `intun --version` and [V1 upgrade and rollback instructions](docs/upgrade.md).
- Verify the five native release binaries before packaging. Check draft and
  published downloads against the tested checksums; mark RCs as prereleases.
- Cover one-way loss, idle and remote-only traffic, interrupted writes and
  manual recovery. Add opt-in [endurance and performance runs](docs/acceptance.md).

See [published releases](https://github.com/spance/inTun/releases) for earlier versions.
