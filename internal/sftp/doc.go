// Package sftp plans and executes file operations on a single remote session.
// Planning does not grant overwrite permission. Execution validates ownership and
// installs completed files individually; a directory is not one transaction.
package sftp
