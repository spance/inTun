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
| Remote overwrite rejected | The server must support atomic POSIX rename. Inspect destination permissions and changes since preflight; a new destination requires a fresh plan. |
| A dialog does not respond | Resize to at least 32 columns and 8 rows. Scroll long fields before deciding; hidden dialogs cannot be approved. |

Diagnostics are off by default. Set `INTUN_LOG` to a private file for one
reproduction and unset it afterward. Logs can contain endpoints and paths.
Share a minimal anonymized excerpt, version, platform, terminal dimensions and
the error code, not a raw log, personal SSH configuration or tunnel history.
See [security reporting](../SECURITY.md).
