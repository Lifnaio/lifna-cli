//go:build !windows

package remote

import (
	"os"
	"os/signal"
	"syscall"
)

func watchResize(onResize func()) func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		for range ch {
			onResize()
		}
	}()
	return func() { signal.Stop(ch); close(ch) }
}
