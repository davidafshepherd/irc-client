package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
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

	// Create an IRC client.
	client := irc.NewClient(conn, nick)

	// Create channels for user input and IRC messages.
	inputs := make(chan string)
	messages := make(chan string)
	serverDone := make(chan error, 1)
	inputDone := make(chan error, 1)
	done := make(chan struct{})
	defer close(done)

	// Read user input from the terminal.
	go func() {
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			select {
			case inputs <- scanner.Text():
			case <-done:
				return
			}
		}

		inputDone <- scanner.Err()
	}()

	// Read IRC messages from the server.
	go func() {
		scanner := bufio.NewScanner(conn)

		for scanner.Scan() {
			select {
			case messages <- scanner.Text():
			case <-done:
				return
			}
		}

		serverDone <- scanner.Err()
	}()

	// Handle user input from the terminal and IRC messages from the server.
	for {
		select {
		// Handle a user input.
		case input := <-inputs:
			if err := client.HandleInput(input); err != nil {
				if errors.Is(err, irc.ErrQuit) {
					return
				}
				log.Print(err)
			}

		// Handle an IRC message.
		case raw := <-messages:
			msg, err := irc.ParseMessage(raw)
			if err != nil {
				log.Printf("Failed to parse IRC message: %v", err)
				continue
			}

			if err := client.HandleMessage(msg); err != nil {
				log.Printf("Failed to handle IRC message: %v", err)
			}

		// Handle the user input stream closing.
		case err := <-inputDone:
			if err != nil {
				log.Printf("Failed to read user input: %v", err)
			}
			return

		// Handle the server connection closing.
		case err := <-serverDone:
			if err != nil {
				log.Printf("Failed to read from IRC server: %v", err)
			}
			fmt.Println("Disconnected from", server)
			return
		}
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
	if !irc.IsValidNick(nick) {
		return fmt.Errorf("invalid IRC nickname")
	}

	// Validate the IRC username.
	if strings.ContainsAny(user, " \t\r\n\x00@") {
		return fmt.Errorf("invalid IRC username")
	}

	// Validate the IRC realname.
	if strings.ContainsAny(realname, "\r\n\x00") {
		return fmt.Errorf("invalid IRC realname")
	}

	return nil
}
