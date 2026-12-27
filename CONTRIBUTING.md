# Contributing to inTun

Use the Go version declared in [go.mod](go.mod) or newer. Run `make run` to
try the UI. Build with `make build` and run `./bin/intun` for a versioned binary.

See the [architecture map](docs/architecture.md) for package ownership and
[testing guide](docs/testing.md) for fixtures, benchmarks and acceptance checks.

1. For bugs, describe the smallest reproducible sequence, expected and observed
   behavior, platform, terminal size and inTun version. Use synthetic hosts and files.
2. Work on a topic branch. Keep changes scoped to one user-visible behavior or
   one engineering concern. Explain any changes to ownership or compatibility.
3. Add a regression test first. Run `go test ./internal/<package>` during
   development and `make check` before submitting. Do not rely on a personal SSH
   server or modify a developer's SSH configuration during tests.
4. Update both READMEs and the unreleased [changelog](CHANGELOG.md) for user-facing
   changes. For UI work, include a reproducible viewport and expected output.
5. Check the staged diff for credentials, identifying hostnames, paths and account
   names. Report sensitive findings [privately](SECURITY.md).
