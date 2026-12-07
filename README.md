# net-cat

![Go](https://img.shields.io/badge/Go-1.21-00ADD8?logo=go&logoColor=white)
![TCP](https://img.shields.io/badge/Network-TCP-informational)
![Reboot01](https://img.shields.io/badge/Reboot01-Go%20track-111111)

A group chat server written in Go, modelled on the `nc` (NetCat) tool. One server, many clients, all talking over TCP.

## Usage

Start the server (the default port is **8989**):

```bash
go run .          # port 8989
go run . 2525     # a chosen port
```

Wrong arguments print:

```
[USAGE]: ./TCPChat $port
```

Join from other terminals with `nc`:

```bash
nc localhost 8989
```

## Features

- Up to **10** people in the chat at once; anyone else is told the chat is full
- A welcome logo, then a prompt for a name (empty or taken names are refused)
- Every message is stamped: `[2026-01-20 15:48:41][Naser]:hello`
- New users see the full chat history when they join
- Everyone is told when someone joins or leaves
- Empty messages are not sent

## How it works

- `main.go` listens on the port and starts one **goroutine** per connection.
- `state.go` keeps the clients and the history in shared memory, protected by a **mutex**.
- `chat.go` builds the timestamp prompt and broadcasts messages. The client list is copied while locked, and the writes happen after the lock is released, so one slow client can't block the others.
- `client.go` handles one person: asking for a name, reading messages and cleaning up when they leave.

## Project structure

```
net-cat/
├── main.go      reads the port, accepts connections
├── client.go    one goroutine per client
├── chat.go      timestamps and broadcasting
├── state.go     shared clients, names and history
└── logo.go      welcome logo
```

## Author

**Naser Alrayes**, built at [Reboot01](https://reboot01.com) in Bahrain, part of the 01 Edu curriculum.
