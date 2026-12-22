//go:build !unix

package cli

import "fmt"

func makeFIFO(path string) error {
	return fmt.Errorf("fifo not supported")
}
