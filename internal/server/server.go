package server

import (
	"net"
	"os"
	"errors"
	"log/slog"
	"time"
	"fmt"
	"bufio"
	"strings"
	"io"
)

var logger = slog.Default().With(
	slog.String("module", "server"),
)

type connCtx struct {
	conn net.Conn
	reader *bufio.Reader
	msgBuffer []byte
}

func newConnCtx(conn net.Conn) *connCtx {
	return &connCtx{
		conn: conn,
		reader: bufio.NewReaderSize(conn, 1024),
		msgBuffer: make([]byte, 0, 1024),
	}
}

func handleConnections(serverLn net.Listener, connList []*connCtx) []*connCtx{
	newConnList := make([]*connCtx, 0, len(connList))

	for _, ctx := range connList {
		conn := ctx.conn

		err := conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	        if err != nil {
			logger.Warn("Failed to setup read timeout",
				"server", serverLn.Addr().String(),
				"conn", conn.RemoteAddr().String(),
				"err", err)
	        }

		line, err := ctx.reader.ReadString('\n')

		if err != nil {
			switch {
			case errors.Is(err, os.ErrDeadlineExceeded):
				// Timed out due to SetDeadline / SetReadDeadline.
				
				// if there's data in the buffer append it to the message buffer
			        ctx.msgBuffer = append(ctx.msgBuffer, line...)

				// Append back to the list for future operations
				newConnList = append(newConnList, ctx)
                        case errors.Is(err, io.EOF):
                                // Connection disconnected cleanly
                                
                                // if there's data in the buffer, log a warning since we expected a complete message
                                ctx.msgBuffer = append(ctx.msgBuffer, line...)
      
                                if len(ctx.msgBuffer) > 0 {
					logger.Warn(fmt.Sprintf("Connection closed with %d outstanding bytes", len(ctx.msgBuffer)),
						"server", serverLn.Addr().String(),
						"conn", conn.RemoteAddr().String())
				} else {
					logger.Info("Connection closed",
						"server", serverLn.Addr().String(),
						"conn", conn.RemoteAddr().String())
				}

				// release connection resources
				conn.Close()
			default:
				// Unhandled error
				logger.Warn("Closing connection due to error",
					"server", serverLn.Addr().String(),
					"conn", conn.RemoteAddr().String(),
					"err", err)

				// release connection resources
				conn.Close()
			}

			continue
		}
		
		// Append line to the buffer
		ctx.msgBuffer = append(ctx.msgBuffer, line...)

		// Remove new line character from read line
		msg := strings.TrimRight(string(ctx.msgBuffer), "\r\n")

		logger.Info(fmt.Sprintf("Client message: %s", msg),
			"server", serverLn.Addr().String(),
			"conn", conn.RemoteAddr().String())

		// Reset buffer
		ctx.msgBuffer = ctx.msgBuffer[:0]

		// Append back to the list for future operations
		newConnList = append(newConnList, ctx)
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
	connList := make([]*connCtx, 0, 10)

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
		   
		connList = append(connList, newConnCtx(conn))
        }

	ln.Close()

}
