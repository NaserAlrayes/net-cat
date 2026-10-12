package main

import (
	"log"
	"net"
	"strings"
)

// handleClient runs in its own goroutine for each connection.
func handleClient(conn net.Conn) {
	defer conn.Close()

	client := addClient(conn)
	if client == nil {
		conn.Write([]byte("Chat is full. Try again later.\n"))
		return
	}
	defer removeClient(conn)

	name, past, err := askName(client)
	if err != nil {
		return
	}

	for _, line := range past {
		conn.Write([]byte(line + "\n"))
	}
	broadcast(name+" has joined our chat...", conn)
	log.Println(name, "connected")
	defer broadcast(name+" has left our chat...", conn)

	for {
		conn.Write([]byte(prompt(name)))
		line, err := client.reader.ReadString('\n')
		if err != nil {
			log.Println(name, "disconnected")
			return
		}
		msg := strings.TrimSpace(line)
		if msg == "" {
			continue
		}
		full := prompt(name) + msg
		saveMessage(full)
		broadcast(full, conn)
	}
}

// askName shows the logo and keeps asking until a free, non-empty name is given.
func askName(c *Client) (string, []string, error) {
	c.conn.Write([]byte(welcome))
	for {
		c.conn.Write([]byte("[ENTER YOUR NAME]: "))
		line, err := c.reader.ReadString('\n')
		if err != nil {
			return "", nil, err
		}
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		past, ok := claimName(c, name)
		if !ok {
			c.conn.Write([]byte("Name already taken, try another.\n"))
			continue
		}
		return name, past, nil
	}
}
