package main

import (
	"gibtty/internals"
	"net/http"
)

// NOTE:executable for the gibtty program
func main() {
	// NOTE:simple port connection and server creation
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		internals.ServerMessage(w, "Gibtty server is now running!")
	})

	port := ":8080"
	internals.PrintMessage("Gibtty server port " + port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		panic(err)
	}
}
