package main

import (
	"fmt"
	"log"
	"net"
	"os"
)

const defaultPort = "8989"

func main() {
	port, ok := parseArgs(os.Args)
	if !ok {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Listening on the port :" + port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue
		}
		go handleClient(conn)
	}
}

// parseArgs returns the port to use, or ok=false if the arguments are wrong.
func parseArgs(args []string) (string, bool) {
	switch len(args) {
	case 1:
		return defaultPort, true
	case 2:
		if validPort(args[1]) {
			return args[1], true
		}
	}
	return "", false
}

// validPort checks the port is a number between 1 and 65535 (strconv isn't allowed).
func validPort(p string) bool {
	if p == "" {
		return false
	}
	n := 0
	for _, r := range p {
		if r < '0' || r > '9' {
			return false
		}
		n = n*10 + int(r-'0')
		if n > 65535 {
			return false
		}
	}
	return n >= 1
}
