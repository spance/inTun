# 003: Confirm a manifest and commit one file at a time

**Accepted.** A recursive rescan after confirmation could include unreviewed
overwrites. Truncating the destination before copying would also lose data on
cancellation.

Bind approval to an immutable, client-owned plan. Stage each file beside the
destination. Use no-replace installation for new files and atomic replacement
for approved overwrites. Refuse an unsupported remote replacement instead of
removing the old file.

The destination needs temporary space. A failed directory sync can leave a
partially updated tree, but completed files are usable. Sync is additive:
destination-only files are not deleted. See [execution rules](../design/sftp-transfer.md).
