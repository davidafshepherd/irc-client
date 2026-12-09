# IRC Client

- [cmd/irc-client](cmd/irc-client) contains the entry point of the application.
- [internal/irc](internal/irc) contains the IRC client implementation:
  - [message.go](internal/irc/message.go) defines IRC messages and parses incoming IRC messages into their prefix, command and parameters.
  - [client.go](internal/irc/client.go) manages the client state, sends IRC commands and handles incoming IRC messages.
#
To start the IRC client, run:

```bash
go run ./cmd/irc-client -server <server_address> -nick <nickname> -user <username> -realname <realname>
```

The client connects to the specified IRC server over TCP and registers using the supplied nickname, username and real name. The `-user` and `-realname` flags are optional, defaulting to `guest` and the supplied nickname, respectively. The client also handles server PING messages and responds with PONG messages to maintain the TCP connection.

Once connected, the client supports the following commands:

| Command | Description |
|---|---|
| `/join <channel>` | Join an IRC channel. |
| `/part` | Leave the current channel. |
| `/nick <nickname>` | Change your nickname. |
| `/quit [message]` | Disconnect from the server with an optional quit message. |

Any input that isn't a command is sent as a message to the current channel. 

To run the tests, run:

```bash
go test ./...
```

This project implements a subset of the protocol described in [RFC 2812](https://datatracker.ietf.org/doc/html/rfc2812).
It requires **Go 1.27.3 or later**.
