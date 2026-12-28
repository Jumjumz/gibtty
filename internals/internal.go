package internals

import (
	"fmt"
	"io"
)

// println wrapper
func PrintMessage(message string) {
	fmt.Println(message)
}

// fprintln wrapper
func ServerMessage(io io.Writer, message string) {
	fmt.Fprintln(io, message)
}
