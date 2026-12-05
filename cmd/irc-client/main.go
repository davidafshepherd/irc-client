package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"strings"

	"github.com/davidafshepherd/irc-client/internal/irc"
)

func main() {
	// Parse command-line arguments.
	var server, nick, user, realname string
	flag.StringVar(&server, "server", "", "IRC server address")
	flag.StringVar(&nick, "nick", "", "IRC nickname")
	flag.StringVar(&user, "user", "guest", "IRC username")
	flag.StringVar(&realname, "realname", "", "IRC realname")
	flag.Parse()

	// Default realname to nickname if not provided.
	if realname == "" {
		realname = nick
	}

	// Validate the command-line arguments.
	if err := validateArgs(server, nick, user, realname); err != nil {
		log.Fatal(err)
	}

	// Create a TCP connection to the IRC server.
	conn, err := net.Dial("tcp", server)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Println("Connected to", server)

	// Set the client's nickname.
	_, err = fmt.Fprintf(conn, "NICK %s\r\n", nick)
	if err != nil {
		log.Fatal(err)
	}

	// Set the client's username and realname.
	_, err = fmt.Fprintf(conn, "USER %s 0 * :%s\r\n", user, realname)
	if err != nil {
		log.Fatal(err)
	}

	// Create a scanner to read any incoming IRC messages from the server.
	scanner := bufio.NewScanner(conn)

	// Handle the incoming IRC messages from the server.
	for scanner.Scan() {
		// Parse the incoming IRC message.
		msg, err := irc.ParseMessage(scanner.Text())
		if err != nil {
			log.Printf("Failed to parse IRC message: %v", err)
			continue
		}

		// Handle the incoming IRC message.
		if err := handleMessage(conn, msg); err != nil {
			log.Printf("Failed to handle IRC message: %v", err)
			continue
		}
	}

	// Validate that no error occurred when reading from the TCP connection.
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

// validateArgs validates the command-line arguments for the IRC client.
func validateArgs(server, nick, user, realname string) error {
	// Validate that the IRC server address is present.
	if server == "" {
		return fmt.Errorf("IRC server address is required. Use -server to specify a server address.")
	}

	// Validate that the IRC nickname is present.
	if nick == "" {
		return fmt.Errorf("IRC nickname is required. Use -nick to specify a nickname.")
	}

	// Validate the IRC nickname.
	if strings.ContainsAny(nick, "\r\n\x00") {
		return fmt.Errorf("invalid IRC nickname")
	}

	// Validate the IRC username.
	if strings.ContainsAny(user, "\r\n\x00") {
		return fmt.Errorf("invalid IRC username")
	}

	// Validate the IRC realname.
	if strings.ContainsAny(realname, "\r\n\x00") {
		return fmt.Errorf("invalid IRC realname")
	}

	return nil
}

// handleMessage handles an incoming IRC message from the server.
func handleMessage(conn net.Conn, msg irc.Message) error {
	switch msg.Command {
	// Handle a NOTICE message.
	case "NOTICE":
		// Validate that the NOTICE message contains exactly 2 parameters.
		if len(msg.Params) != 2 {
			return fmt.Errorf("invalid NOTICE: expected 2 parameters, got %d", len(msg.Params))
		}

		fmt.Printf("[NOTICE] %s\n", msg.Params[1])

	// Handle a PING message.
	case "PING":
		// Validate that the PING message contains exactly 1 parameter.
		if len(msg.Params) != 1 {
			return fmt.Errorf("invalid PING: expected 1 parameter, got %d", len(msg.Params))
		}

		// Extract and validate the parameter.
		server := msg.Params[0]
		if server == "" {
			return fmt.Errorf("invalid PING: parameter cannot be empty")
		}

		fmt.Printf("[PING] %s\n", server)

		// Reply with a PONG message.
		_, err := fmt.Fprintf(conn, "PONG :%s\r\n", server)
		if err != nil {
			return fmt.Errorf("failed to send PONG: %w", err)
		}

		fmt.Printf("[PONG] %s\n", server)

	// Handle other messages.
	default:
		fmt.Printf("[%s] %s\n", msg.Command, strings.Join(msg.Params, " "))
	}

	return nil
}
