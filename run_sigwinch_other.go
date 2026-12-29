//go:build !unix

package ochazuke

import "os"

func watchResize() <-chan os.Signal {
	return nil
}
