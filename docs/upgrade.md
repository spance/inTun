# V1 to V2

Keep the old executable until a real connection and a restart work. A V1.2.0
installation needs no configuration conversion. Some later development builds
already have UDP and tunnel history; check what is actually installed rather
than assuming those features from a `git describe` version.

## Before switching

1. Finish or cancel SFTP work. Stop the tunnels and exit all instances before
   replacing a binary or copying history. Do not run both versions on the
   same listening ports.
2. Keep a private backup of any `intun/tunnel-history` directory under the
   OS configuration root: `$XDG_CONFIG_HOME` (default `~/.config`) on Linux,
   `~/Library/Application Support` on macOS or `%AppData%` on Windows.
   A missing directory is normal. The profile key is hashed, but the JSON
   contains **readable forwarding addresses and ports**. Do not share it.
3. Pick the intended tag and OS/architecture on [Releases](https://github.com/spance/intun/releases).
   Compare the file's SHA-256 with its line in `checksums-sha256.txt` from
   that tag **before** running it. Use the platform's checksum command, e.g.
   `sha256sum intun-linux-amd64`, `shasum -a 256 intun-darwin-arm64` or
   `Get-FileHash .\intun-windows-amd64.exe -Algorithm SHA256`.
4. Install the verified file as `intun` (`intun.exe` on Windows). On Unix,
   grant execute permission. Check which binary will run using
   `command -v intun` or `Get-Command intun`. A V2 release prints `inTun <tag>` with
   `intun --version`; source builds can show a development revision.

## First connection

- Keep `~/.ssh/config`, keys and `~/.ssh/known_hosts` in place. inTun reads
  [supported OpenSSH directives](../README.md#configuration), not the
  complete external SSH client configuration. Compare the resolved account,
  port, jump chain, identity files and agent. If asked to trust a key,
  verify its fingerprint independently. Investigate conflicts; do not
  delete known hosts to make a connection succeed.
- Create a Local TCP mapping to a known service. Check both endpoint labels,
  wait for **Running** and exchange data. Running describes the SSH connection
  and listener, not application readiness. Stop and restart inTun. Reopening
  the same profile and mode should prefill the last successful addresses;
  changing the alias, account, address, port or jump chain can select a new
  profile. Saved defaults never start a listener automatically.
- Check one disposable SFTP file in each direction before using recursive
  sync. Local uploads, Remote downloads. Every overwrite and directory
  sync requires approval. [Review skip and interruption rules](design/sftp-transfer.md).

## UDP deployment

TCP, SOCKS5 and SFTP do **not** need a remote inTun installation. For either
UDP direction, install a matching build for the **remote** OS and CPU.
The SSH account must be allowed to execute commands. Check the non-interactive
environment, for example on a Unix host:

```sh
ssh example 'command -v intun && intun --version'
```

The output should identify the intended V2 build. A shell startup script that
prints banners on stdout can corrupt the [relay protocol](protocols/udp-relay.md).
The SSH session starts the relay on demand; there is no daemon to start.
Test a loopback mapping with a real UDP request and reply. A Remote UDP
listener belongs to the remote process, not OpenSSH's TCP forwarding rules.
Only use a non-loopback bind when intentionally exposing the socket.

## Rollback

Stop all affected tunnels and exit inTun. Restore the previous local binary.
If the previous setup used UDP, coordinate restoring its compatible relay
with other users of the remote installation. Otherwise use the original TCP
mappings; V1.2.0 cannot run V2 UDP mappings. Keep V2 history separate or
restore the private backup with the original permissions. Verify a TCP round
trip and check the listener was released after Stop.

Downgrading does not reverse completed file transfers, remove trusted hosts
or resume interrupted streams. Inspect the [transfer result](troubleshooting.md)
and destination before retrying an interrupted operation.
