# Changelog

## v2.0.0

inTun 2.0 adds UDP forwarding over SSH, safer SFTP transfers and a redesigned
terminal interface. Local TCP, remote TCP and dynamic SOCKS5 forwarding
continue to work without installing inTun on the server.

### Upgrading from V1

Keep the old executable and back up your tunnel history before upgrading.
Check the download against `checksums-sha256.txt` and run `intun --version`.
For UDP only, install a compatible `intun` in the remote account's
non-interactive `PATH`. Each tunnel forwards one protocol. UDP preserves
datagrams but still inherits TCP head-of-line blocking.

[Upgrade and rollback](https://github.com/spance/inTun/blob/v2.0.0/docs/upgrade.md) · [中文使用说明](https://github.com/spance/inTun/blob/v2.0.0/README_CN.md)

### Tunnels and SFTP

- Separate SSH transport, session contracts, tunnel lifecycle and monitoring.
  A tunnel becomes Running only when the forward is ready.
- Add independent Local and Remote UDP forwarding through a compatible remote
  inTun relay. TCP forwarding does not require this relay.
- Remember successful mappings by SSH profile and forward mode.
- Add SFTP preflight plans, explicit overwrite approval, atomic replacement,
  permission handling and reports for skipped entries.
- Switch between detailed and compact tunnel views with `Tab`. Press `?`
  for contextual shortcuts and the full build version. SFTP listings and
  scrollable confirmations adapt to the available terminal space.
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

### Release verification

- Exercise the binary with terminal, OpenSSH, UDP, SFTP and recovery scenarios
  before publishing a release.
- Verify the five native release binaries before packaging. Check draft and
  published downloads against the tested checksums; mark RCs as prereleases.
- Cover one-way loss, idle and remote-only traffic, interrupted writes and
  manual recovery. Add opt-in [endurance and performance runs](https://github.com/spance/inTun/blob/v2.0.0/docs/acceptance.md).

## Earlier versions

See [published releases](https://github.com/spance/inTun/releases).
