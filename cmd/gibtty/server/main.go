package main

import (
	"gibtty/internal"
	"log"
	"net/http"
)

// NOTE:executable for the gibtty program
func main() {
	// NOTE:simple port connection and server creation
	// TODO:create a server using server mux
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		internal.ServerMessage(w, "Gibtty server is now running!")
	})

	port := ":8080"
	internal.PrintMessage("Gibtty server " + port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
