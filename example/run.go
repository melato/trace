package example

import (
	"fmt"
)

func Run() error {
	if Trace {
		fmt.Printf("run\n")
	}
	return nil
}
