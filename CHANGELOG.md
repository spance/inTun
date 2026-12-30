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
- Let cancelled SFTP transfers clean up staged files before closing the driver.
- Report remote UDP bind failures separately from a missing relay.
- Reduce routine SSH probes to once every 30 seconds. Check sooner when
  outbound traffic stalls and preserve the timeout cause during shutdown.
- Exercise the binary with terminal, OpenSSH, UDP, SFTP and recovery scenarios
  before publishing a release.
- Gate releases on native Windows ConPTY tests, including named-pipe agent
  authentication, file sharing conflicts, Unicode paths and repeated restarts.

See [published releases](https://github.com/spance/inTun/releases) for earlier versions.
