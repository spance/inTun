# Troubleshooting

| Symptom | First checks |
| --- | --- |
| SSH works elsewhere, but inTun fails | Compare alias, resolved host, user, port, proxy jumps and identities. inTun reads supported directives and uses a Go SSH client, not the external ssh executable. |
| Connecting persists | Check for a pending host key, passphrase or second-factor question. Authentication prompts pause the handshake timer. A forward still needs its listener. |
| Unknown or changed host key | Verify the fingerprint with the host operator before accepting a new key. Changed keys and unreadable known_hosts files fail closed. Do not discard the file to bypass verification. |
| TCP works, UDP fails | Check the remote noninteractive PATH and matching relay version. Check the UDP bind independently of TCP. See [relay startup](protocols/udp-relay.md). |
| UDP_LISTEN_FAILED | Check the listen address and port on the listener side, local for Local UDP or remote for Remote UDP. A bind conflict does not require reinstalling the relay. |
| Running but no replies | Check which side listens, which side resolves the target and whether the target service is reachable there. Ready does not probe the destination application. |
| SFTP shows skipped entries | Review the report for links, special files or denied access. A lost session stops the transfer. Reopen the browser and re-plan. |
| File changed since preflight | Compare the source and destination, stop any other writers, then start a new sync. Approval does not carry over to the new plan. |
| Interrupted write or disk full | Check free space for a complete staged copy alongside the original. Inspect the destination and any [leftover staging files](design/sftp-transfer.md) before retrying. |
| Remote overwrite rejected | The server must support atomic POSIX rename. Inspect destination permissions and changes since preflight; a new destination requires a fresh plan. |
| A dialog does not respond | Resize to at least 32 columns and 8 rows. Scroll long fields before deciding; hidden dialogs cannot be approved. |

Diagnostics are off by default. Set `INTUN_LOG` to a private file for one
reproduction and unset it afterward. Logs can contain endpoints and paths.
Share a minimal anonymized excerpt, version, platform, terminal dimensions and
the error code, not a raw log, personal SSH configuration or tunnel history.
See [security reporting](../SECURITY.md).

## Silent network loss

After an office uplink change, VPN switch or NAT timeout, an existing SSH
connection may stop passing data without either side closing it. Both TCP
forwards and the UDP relay depend on SSH. A timeout identifies the missing
SSH reply, not which router, firewall or service caused it.

- **Idle:** inTun measures RTT at connection time, then checks every 30 seconds.
  A lost path can take about 35 seconds to detect, including 5 seconds for
  the reply. This also applies when only the remote side tries to send and
  nothing reaches the local process.
- **Local activity:** if a write to the SSH transport sees no incoming SSH
  data for 1 second, inTun can check early. With no reply to that check,
  expect an error after about 6 seconds, plus screen refresh. Early checks
  are spaced at least 15 seconds apart; a recent one can delay detection.
- **SSH still replies:** a quiet UDP service, a stalled application or a
  refused target connection does not by itself mean the tunnel is down.
  Check the target separately. TX counts bytes sent into the forward, not
  confirmed delivery to the destination.

When the path works again, press `r` to reconnect. Existing TCP streams must
be reopened. inTun does not replay lost datagrams or interrupted file writes.
