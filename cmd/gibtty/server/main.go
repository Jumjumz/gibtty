package main

import (
	"errors"
	"gibtty/internal"
	"io"
	"net"
)

// TODO:create a gibtty tcp server
// NOTE:executable for the gibtty program
func main() {
	var socket, port string = "tcp", ":1431"
	gibtty, err := net.Listen(socket, port)
	if err != nil {
		internal.LogFatalError(err)
	}
	defer gibtty.Close()
	internal.PrintMessage("Echo server listining on " + port)

	for {
		conn, err := gibtty.Accept()
		if err != nil {
			internal.LogFatalError(err)
			continue
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	addr := conn.RemoteAddr().String()
	internal.PrintMessage("connected: " + addr)

	buff := make([]byte, 1024)

	for {
		n, err := conn.Read(buff)
		if n > 0 {
			if _, werr := conn.Write(buff[:n]); werr != nil {
				internal.LogFatalError(werr)
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				internal.PrintMessage("disconnected: " + addr)
			} else {
				internal.LogFatalError(err)
			}

			return
		}
	}
}
