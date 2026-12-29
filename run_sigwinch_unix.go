//go:build unix

package ochazuke

import (
	"os"
	"os/signal"
	"syscall"
)

func watchResize() <-chan os.Signal {
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, syscall.SIGWINCH)
	return ch
}
