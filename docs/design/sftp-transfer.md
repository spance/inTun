# SFTP transfer safety

1. The focused panel is the source. Local means upload; Remote means download.
   The UI passes an explicit direction and both paths, never a rendered label.
2. [Plan](../../internal/sftp/sync_plan.go) builds a manifest on one client.
   It inspects entries without following symlinks. Recursive scans report
   skipped links, special files and per-entry access errors. A single-file
   failure is not silently converted into a successful skip.
3. The UI shows source, destination and the impact of the plan. All directory
   operations and every overwrite need approval, in either direction.
   Confirmed returns an approved copy; it does not scan the tree again.
4. [Execute](../../internal/sftp/sync_execute.go) checks the client and approval,
   then processes only planned entries. New source files are not implicitly added.
   A destination that appeared after planning has no overwrite permission.
5. [Staging](../../internal/sftp/atomic_transfer.go) writes a sibling temporary
   file, checks the destination again and installs the completed file. A confirmed
   replacement preserves permission bits. A remote overwrite needs POSIX rename
   support. There is no fallback that deletes the old file first.

Cancellation and lost transport abort the run. Individual recursive skips are
reported separately. Already installed files remain: there is no directory-wide
rollback. Approval covers a **path**, not a hash or immutable identity of a
destination. Path checks cannot protect against every concurrent filesystem
mutation. See [the decision](../decisions/003-atomic-transfer.md).

The UI keeps the result visible until acknowledged. Closing the browser
invalidates pending operations; a late refresh must not update a new session.
After cancellation the client rejects new work immediately. In the background
it gives the active operation up to 1.5 seconds to remove its staging file
before forcing the driver closed. A lost connection or a longer stall can
still leave a remote temporary file. A partial copy is never installed.
