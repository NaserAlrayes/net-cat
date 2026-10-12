package main

import (
	"net"
	"time"
)

func timestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// prompt builds "[time][name]:".
func prompt(name string) string {
	return "[" + timestamp() + "][" + name + "]:"
}

// broadcast sends text to every named client except the sender.
// The list is copied under the lock, and the writes happen outside it.
func broadcast(text string, sender net.Conn) {
	mu.Lock()
	var targets []*Client
	for conn, c := range clients {
		if conn != sender && c.name != "" {
			targets = append(targets, c)
		}
	}
	mu.Unlock()

	for _, c := range targets {
		_, err := c.conn.Write([]byte("\n" + text + "\n" + prompt(c.name)))
		if err != nil {
			continue // that client's own goroutine will clean up
		}
	}
}
