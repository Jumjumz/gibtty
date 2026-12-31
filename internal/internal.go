package internal

import (
	"fmt"
	"io"
	"log"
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

// log.Fatal wrapper
func LogFatalError(err error) {
	log.Fatal(err)
}
