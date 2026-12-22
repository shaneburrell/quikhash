//go:build !unix

package manifest

import "fmt"

func makeFIFO(path string) error {
	return fmt.Errorf("fifo not supported")
}
