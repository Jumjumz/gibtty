package main

import (
	"gibtty/internal"
	"net/http"
)

// NOTE:executable for the gibtty program
func main() {
	// NOTE:server creation with new serve mux
	gibtty := http.NewServeMux()
	gibtty.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		internal.ServerMessage(w, "Gibtty server running in home route")
	})

	port := ":8080"
	internal.PrintMessage("Gibtty server " + port)

	err := http.ListenAndServe(port, gibtty)
	if err != nil {
		internal.LogFatalError(err)
	}
}
