package sftp

import (
	pathpkg "path"
	"path/filepath"
	"strings"
)

// JoinRemotePath uses remote slash semantics regardless of the client platform.
func JoinRemotePath(base string, parts ...string) string {
	path := strings.TrimRight(base, "/")
	for _, part := range parts {
		part = filepath.ToSlash(part)
		part = strings.ReplaceAll(part, "\\", "/")
		part = strings.Trim(part, "/")
		if part == "" || part == "." {
			continue
		}
		if path == "" {
			path = "/" + part
		} else {
			path += "/" + part
		}
	}
	if path == "" {
		return "/"
	}
	return path
}

// RemoteDir returns a parent using remote path syntax.
func RemoteDir(remotePath string) string {
	dir := pathpkg.Dir(remotePath)
	if dir == "." {
		return "/"
	}
	return dir
}

// RemoteBase extracts the last remote path component.
func RemoteBase(remotePath string) string {
	return pathpkg.Base(remotePath)
}

// ValidEntryName requires a single path component on both filesystems.
func ValidEntryName(name string) bool {
	return name != "." && filepath.IsLocal(name) && !strings.ContainsAny(name, "/\\\x00")
}
