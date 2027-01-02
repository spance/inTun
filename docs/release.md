# Release checklist

Keep a record of the exact revision, toolchain, tested filenames, SHA-256,
runner OS/CPU, pass/fail/skip counts and outstanding exceptions. Use sanitized
summaries, not a copy of a developer's terminal, test workspace or home directory.
A workflow definition is not evidence of a successful run.

## Before a tag

1. Freeze changes on the development branch. Review the diff, both READMEs,
   [upgrade and rollback](upgrade.md), [changelog](../CHANGELOG.md) and
   outstanding regressions. Check `git status --short` and `git diff --check`.
2. Run `make acceptance`, the [Windows gate](acceptance.md#native-windows)
   and `bash scripts/release-test.sh`. Confirm IPv6 actually ran. Investigate
   unexpected skips. Confirm fault recovery, interrupted writes and resource
   trends from [endurance](acceptance.md#endurance); compare like-for-like
   [measurements](performance.md). A cross-build is not native evidence.
3. Review tracked and proposed files, including every preview frame, test
   fixtures, shell output and release notes. Add a nonempty `## <tag>` section
   to `CHANGELOG.md` (including for an RC). Use absolute links and preview
   the exact body with `bash scripts/release.sh notes <tag>`. Block credentials,
   private keys, tokens, personal paths, usernames, machine names and private
   domains or addresses. Use disposable lab identities and example domains.
   Gitleaks checks history and the working tree; it cannot review pixels or
   decide which names are private. Inspect packaged binaries for local paths.
4. Rehearse [Build and Release](../.github/workflows/release.yml) by pushing
   the frozen revision to `release/<tag>` (for example, `release/v2.0.0`) or
   by manual dispatch. The branch push also checks the matching release notes.
   Both build `dev-<revision>`, never publish and upload `verified-bundle`
   for seven days. Review all five jobs. Rehearsal
   is not proof for a differently versioned tag build.
5. **Stop for approval** of the exact revision, tag and release notes.
   A tag push starts publishing automatically. Never push a disposable tag
   for a dry run.

## Tag workflow

Only `vX.Y.Z-rc.N` (positive N) and stable `vX.Y.Z` are accepted. RCs
are prereleases and must not become Latest. The [packager](../scripts/release.sh)
also checks for a matching tag push. Only the publish job has release write
access. The [offline test](../scripts/release-test.sh) exercises tag rules,
corrupted uploads and downloads and incorrect release metadata without a token.

| Platform | Architectures | Executable checks |
| --- | --- | --- |
| Linux | amd64, arm64 | Loopback OpenSSH, Expect, PTY regression, soak |
| macOS | amd64, arm64 | Loopback OpenSSH, Expect, PTY regression, soak |
| Windows | amd64 | Native Go, ConPTY regression, named pipes, file locks, soak |

Each [native runner](https://docs.github.com/en/actions/reference/runners/github-hosted-runners)
checks its architecture, builds once with `-trimpath`, checks `--version`
and records a digest **before** testing that file via `INTUN_E2E_BIN`.
The native jobs include a short mixed workload (`INTUN_E2E_DURATION=25s`,
at least four rounds) to exercise the platform counters and cleanup. This
does not replace a separate long run.
Packaging compares all five digests before producing `checksums-sha256.txt`.
The publish job verifies the bundle and downloads the draft to check every
byte before [publishing](https://cli.github.com/manual/gh_release_edit).
It then checks [release metadata](https://cli.github.com/manual/gh_release_view)
and downloads the public assets again. No job rebuilds after acceptance.

## After publication

- Inspect the release page, channel, previous stable Latest for RCs, reviewed
  notes, five executables and manifest. Download independently and compare the
  manifest with the one retained by the run. With all assets in one directory,
  use `sha256sum -c checksums-sha256.txt` or `shasum -a 256 -c checksums-sha256.txt`.
- If a draft check fails, leave it unpublished and investigate. A failure
  **after publication** does not retract the release. Stop promotion, notify
  maintainers and reconcile the downloaded assets with the original evidence.
  Do not silently replace public bytes or move an existing tag.
- Run the RC field trial on real networks and terminals before a separate
  stable decision. Retest fixes, verify rollback and rerun the entire tag
  workflow for stable; do not relabel an RC binary as stable.
