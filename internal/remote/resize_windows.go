//go:build windows

package remote

// Windows has no SIGWINCH; the initial size is sent and kept.
func watchResize(func()) func() { return func() {} }
