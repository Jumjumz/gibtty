package internal

import (
	"fmt"
	"io"
)

// NOTE:this is just a test file for internal
// functions will be use in the future

// println wrapper
func PrintMessage(message string) {
	fmt.Println(message)
}

// fprintln wrapper
func ServerMessage(w io.Writer, message string) {
	fmt.Fprintln(w, message)
}
