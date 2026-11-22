package server

import (
	"net"
	"os"
	"errors"
	"log/slog"
	"time"
	"fmt"
)

var logger = slog.Default().With(
	slog.String("module", "server"),
)

func handleConnections(serverLn net.Listener, connList []net.Conn) []net.Conn {
	newConnList := make([]net.Conn, 0, len(connList))

	for _, conn := range connList {
		buf := make([]byte, 1024)

		err := conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	        if err != nil {
			logger.Warn("Failed to setup read timeout",
				"server", serverLn.Addr().String(),
				"conn", conn.RemoteAddr().String(),
				"err", err)
	        }

		bytes_read, err := conn.Read(buf)

		if err != nil {
			switch {
			case errors.Is(err, os.ErrDeadlineExceeded):
				// Timed out due to SetDeadline / SetReadDeadline.
				// Append back to the list for future operations
				newConnList = append(newConnList, conn)
			default:
				logger.Warn("Closing connection due to error",
					"server", serverLn.Addr().String(),
					"conn", conn.RemoteAddr().String(),
					"err", err)
				conn.Close()
			}

			continue
		}

		logger.Info(fmt.Sprintf("Read %d bytes", bytes_read),
			"server", serverLn.Addr().String(),
			"conn", conn.RemoteAddr().String())

		// Append back to the list for future operations
		newConnList = append(newConnList, conn)
	}

	return newConnList
}

func StartServer(username string) {
	// Listen at localhost. Port 0 allows the port to be automatically chosen
	serverAddressStr := "127.0.0.1:0"
	ln, err := net.Listen("tcp4", serverAddressStr)

	if err != nil {
		panic(err)
	}

	logger.Info("Listening",
		"server", ln.Addr().String())

	tcpLn, _ := ln.(*net.TCPListener)

	// Reserve capacity for the list of connection
	connList := make([]net.Conn, 0, 10)

	for {
		// handle existing connections
		connList = handleConnections(ln, connList)

	        // Configure listener to dont block the thread while waiting for a new connection
                if err := tcpLn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
			logger.Warn("Failed to configure listener deadline timeout",
				"server", ln.Addr().String(),
				"err", err)
	        }

		conn, err := ln.Accept()

		if err != nil {
			switch {
			case errors.Is(err, os.ErrDeadlineExceeded):
			default:
				logger.Error("Failed to establish connection",
					"server", ln.Addr().String(),
					"err", err)
			}
			continue
		}
		
		logger.Info("Connection established",
			"server", ln.Addr().String(),
			"conn", conn.RemoteAddr().String())
		   
		connList = append(connList, conn)
        }

	ln.Close()

}
