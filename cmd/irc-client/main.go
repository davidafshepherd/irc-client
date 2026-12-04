package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"regexp"
	"strings"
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

	// Validate command-line arguments.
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

	// Create a scanner to read any incoming messages.
	scanner := bufio.NewScanner(conn)

	// Read and print the incoming messages.
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	// Validate that no error occurred while reading.
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

// validateArgs validates the command-line arguments for the IRC client.
func validateArgs(server, nick, user, realname string) error {
	// Validate that the server address is present.
	if server == "" {
		return fmt.Errorf("IRC server address is required. Use -server to specify a server address.")
	}

	// Validate that the nickname is present.
	if nick == "" {
		return fmt.Errorf("IRC nickname is required. Use -nick to specify a nickname.")
	}

	// Validate the nickname.
	nickPattern := regexp.MustCompile("^[a-zA-Z\\[\\]\\\\`_^{|}][a-zA-Z0-9\\[\\]\\\\`_^{|}-]*$")
	if !nickPattern.MatchString(nick) {
		return fmt.Errorf("invalid IRC nickname: %q", nick)
	}

	// Validate the username.
	if user == "" || strings.ContainsAny(user, " \t\r\n\x00@") {
		return fmt.Errorf("invalid IRC username: %q", user)
	}

	// Validate the realname.
	if strings.ContainsAny(realname, "\r\n\x00") {
		return fmt.Errorf("invalid IRC realname: %q", realname)
	}

	return nil
}
