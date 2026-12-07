package example

import (
	"fmt"
)

func Run() error {
	if traceRun {
		fmt.Printf("run\n")
	}
	return nil
}
