//go:build !windows
// +build !windows

package main

import "syscall"

// diskFreeBytes returns the bytes available to unprivileged users on path's
// filesystem, or 0 when it cannot be determined (the precheck is then skipped).
func diskFreeBytes(path string) uint64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0
	}
	return uint64(st.Bavail) * uint64(st.Bsize)
}
