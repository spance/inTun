# Development

Use the Go toolchain in [go.mod](../go.mod). The interactive binary needs a
terminal. `make run` starts from source; `make build` writes a versioned
`bin/intun`. Run the latter for a realistic command-line check. The remote
UDP command must be available on the remote noninteractive PATH.

## Find the smallest change

- Adding a field to an SSH profile? Check resolution, cloning and whether the
  field changes history identity. Keep an alias and its resolved endpoint distinct.
- Adding a forward? Start with [the model](decisions/001-forward-model.md).
  Validate both endpoints, then implement listener readiness, cancellation and
  shutdown. Cover both the error and late-success paths before adding a form.
- Changing file operations? Preserve the distinction between entry-level skips
  and terminal session failures. Keep path handling on the appropriate side.
- Changing UI behavior? Identify the [input owner](design/tui-architecture.md)
  first. Test transitions independently of theme and width.

Keep transport dependencies out of page models. Prefer a small interface
defined by its consumer to a mock of a whole subsystem. Package comments
describe ownership; explain invariants at the lock, cancellation or commit
point where they matter.

Use [focused tests](testing.md) while iterating. Before submission review
`git diff --check`, new untracked files, docs and the unreleased changelog.
Never include real hosts, private paths or authentication materials in fixtures.
See [contribution guidelines](../CONTRIBUTING.md).
