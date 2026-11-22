package main

import (
	"fmt"
	"flag"
	"os"
	"strings"
	"example/chat-cli/internal/server"
)

func printUsage(execStr string) {
	fmt.Fprintf(os.Stderr, "Usage: %s start -u <username>\n", execStr)
}

func main() {

	serverStartCmd := flag.NewFlagSet("start", flag.ExitOnError)
	serverHostUserFlag := serverStartCmd.String("u", "", "username to use in chat")

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: expected at least 2 arguments, but got %d\n", len(os.Args))
		printUsage(os.Args[0])
		os.Exit(1)
	}

	switch os.Args[1] {
	
	case "start":
		serverStartCmd.Parse(os.Args[2:])

		username := strings.TrimSpace(*serverHostUserFlag)

		if len(username) == 0 {
			fmt.Fprintf(os.Stderr, "Error: username should not be empty\n")
		        printUsage(os.Args[0])
			os.Exit(1)
		}

		server.StartServer(username)

	default:
		fmt.Fprintf(os.Stderr, "Error: unexpected command `%s`\n", os.Args[1])
		printUsage(os.Args[0])
		os.Exit(1)
		
	}
}
