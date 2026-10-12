package main

import (
	"bufio"
	"net"
	"sync"
)

const maxClients = 10

// Client holds everything about one connected person.
type Client struct {
	conn   net.Conn
	name   string
	reader *bufio.Reader
}

// Shared data, always accessed while holding mu.
var (
	clients = make(map[net.Conn]*Client)
	history []string
	mu      sync.Mutex
)

// addClient reserves a seat. Returns nil if the chat is full.
func addClient(conn net.Conn) *Client {
	mu.Lock()
	defer mu.Unlock()
	if len(clients) >= maxClients {
		return nil
	}
	c := &Client{conn: conn, reader: bufio.NewReader(conn)}
	clients[conn] = c
	return c
}

// removeClient frees the seat.
func removeClient(conn net.Conn) {
	mu.Lock()
	delete(clients, conn)
	mu.Unlock()
}

// claimName sets the name if it's free and returns a copy of the history.
func claimName(c *Client, name string) ([]string, bool) {
	mu.Lock()
	defer mu.Unlock()
	for _, other := range clients {
		if other.name == name {
			return nil, false
		}
	}
	c.name = name
	past := make([]string, len(history))
	copy(past, history)
	return past, true
}

// saveMessage adds a message to the history.
func saveMessage(msg string) {
	mu.Lock()
	history = append(history, msg)
	mu.Unlock()
}
