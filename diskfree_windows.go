//go:build windows
// +build windows

package main

// diskFreeBytes is not implemented on windows; the upload precheck is skipped.
func diskFreeBytes(path string) uint64 { return 0 }
