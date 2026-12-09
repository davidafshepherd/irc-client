package irc

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// Custom error used to signal the client to terminate gracefully.
var ErrQuit = errors.New("quit requested")

// Client represents an IRC client.
type Client struct {
	conn       io.Writer
	nick       string
	registered bool
	channel    string
}

// NewClient creates an IRC client.
func NewClient(conn io.Writer, nick string) *Client {
	return &Client{
		conn:       conn,
		nick:       nick,
		registered: false,
		channel:    "",
	}
}

// send sends an IRC message to the server.
func (c *Client) send(message string) error {
	// Validate the message length.
	if 510 < len(message) {
		return fmt.Errorf("IRC message exceeds maximum length of 512 bytes")
	}

	// Validate the message characters.
	if strings.ContainsAny(message, "\r\n\x00") {
		return fmt.Errorf("IRC message contains invalid characters")
	}

	// Send the message with its CRLF terminator.
	_, err := fmt.Fprintf(c.conn, "%s\r\n", message)
	if err != nil {
		return fmt.Errorf("failed to send IRC message: %w", err)
	}

	return nil
}

// HandleInput handles a user input from the terminal.
func (c *Client) HandleInput(input string) error {
	// Validate the input characters.
	if strings.ContainsAny(input, "\r\n\x00") {
		return fmt.Errorf("user input contains invalid characters")
	}

	// Extract the command and its arguments.
	fields := strings.Fields(input)

	// Handle an empty input.
	if len(fields) == 0 {
		return nil
	}

	switch strings.ToLower(fields[0]) {
	// Handle the join command.
	case "/join":
		if len(fields) != 2 {
			return fmt.Errorf("usage: /join <channel>")
		}

		if c.channel != "" {
			return fmt.Errorf("already joined %s; use /part first", c.channel)
		}

		channel := fields[1]

		if !IsValidChannel(channel) {
			return fmt.Errorf("invalid IRC channel: %q", channel)
		}

		if err := c.send("JOIN " + channel); err != nil {
			return err
		}

	// Handle the part command.
	case "/part":
		if len(fields) != 1 {
			return fmt.Errorf("usage: /part")
		}

		if c.channel == "" {
			return fmt.Errorf("not currently in a channel")
		}

		if err := c.send("PART " + c.channel); err != nil {
			return err
		}

	// Handle the nick command.
	case "/nick":
		if len(fields) != 2 {
			return fmt.Errorf("usage: /nick <nickname>")
		}

		nick := fields[1]

		if !IsValidNick(nick) {
			return fmt.Errorf("invalid IRC nickname: %q", nick)
		}

		if equalIRC(c.nick, nick) {
			return fmt.Errorf("already using %s", nick)
		}

		if err := c.send("NICK " + nick); err != nil {
			return err
		}

	// Handle the quit command.
	case "/quit":
		if len(fields) < 1 {
			return fmt.Errorf("usage: /quit <message>")
		}

		message := ""
		if 1 < len(fields) {
			message = strings.TrimPrefix(input, fields[0])
			message = strings.TrimSpace(message)
		}

		if message != "" {
			if err := c.send("QUIT :" + message); err != nil {
				return err
			}
		} else {
			if err := c.send("QUIT"); err != nil {
				return err
			}
		}

		return ErrQuit

	// Handle unknown commands and sending messages.
	default:
		if strings.HasPrefix(input, "/") {
			return fmt.Errorf("unknown command: %s", fields[0])
		}

		if c.channel == "" {
			return fmt.Errorf("not currently in a channel")
		}

		if err := c.send("PRIVMSG " + c.channel + " :" + input); err != nil {
			return err
		}

		fmt.Printf("[PRIVMSG] %s -> %s: %s\n", c.nick, c.channel, input)
	}

	return nil
}

// HandleMessage handles an IRC message from the server.
func (c *Client) HandleMessage(msg Message) error {
	switch {
	// Handle a RPL_WELCOME message.
	case msg.Command == "001":
		if msg.Prefix == "" {
			return fmt.Errorf("invalid 001: prefix cannot be empty")
		}

		if len(msg.Params) != 2 {
			return fmt.Errorf("invalid 001: expected 2 parameters, got %d", len(msg.Params))
		}

		if msg.Params[0] == "" {
			return fmt.Errorf("invalid 001: nickname cannot be empty")
		}

		if msg.Params[1] == "" {
			return fmt.Errorf("invalid 001: welcome message cannot be empty")
		}

		c.nick = msg.Params[0]
		c.registered = true

		fmt.Printf("[001] %s\n", msg.Params[1])

	// Handle a PING message.
	case msg.Command == "PING":
		if len(msg.Params) != 1 {
			return fmt.Errorf("invalid PING: expected 1 parameter, got %d", len(msg.Params))
		}

		if msg.Params[0] == "" {
			return fmt.Errorf("invalid PING: server cannot be empty")
		}

		fmt.Printf("[PING] %s\n", msg.Params[0])

		if err := c.send("PONG :" + msg.Params[0]); err != nil {
			return err
		}

		fmt.Printf("[PONG] %s\n", msg.Params[0])

	// Handle a JOIN message.
	case msg.Command == "JOIN":
		if msg.Prefix == "" {
			return fmt.Errorf("invalid JOIN: prefix cannot be empty")
		}

		if len(msg.Params) != 1 {
			return fmt.Errorf("invalid JOIN: expected 1 parameter, got %d", len(msg.Params))
		}

		if msg.Params[0] == "" {
			return fmt.Errorf("invalid JOIN: channel cannot be empty")
		}

		nick := extractNick(msg.Prefix)
		channel := msg.Params[0]

		if nick == "" {
			return fmt.Errorf("invalid JOIN: nickname cannot be empty")
		}

		if equalIRC(c.nick, nick) {
			c.channel = channel
		}

		fmt.Printf("[JOIN] %s joined %s\n", nick, channel)

	// Handle a PART message.
	case msg.Command == "PART":
		if msg.Prefix == "" {
			return fmt.Errorf("invalid PART: prefix cannot be empty")
		}

		if len(msg.Params) != 1 && len(msg.Params) != 2 {
			return fmt.Errorf("invalid PART: expected 1 or 2 parameters, got %d", len(msg.Params))
		}

		if msg.Params[0] == "" {
			return fmt.Errorf("invalid PART: channel cannot be empty")
		}

		nick := extractNick(msg.Prefix)
		channel := msg.Params[0]

		if nick == "" {
			return fmt.Errorf("invalid PART: nickname cannot be empty")
		}

		if equalIRC(c.nick, nick) && equalIRC(c.channel, channel) {
			c.channel = ""
		}

		if len(msg.Params) == 2 && msg.Params[1] != "" {
			fmt.Printf("[PART] %s left %s (%s)\n", nick, channel, msg.Params[1])
		} else {
			fmt.Printf("[PART] %s left %s\n", nick, channel)
		}

	// Handle a NICK message.
	case msg.Command == "NICK":
		if msg.Prefix == "" {
			return fmt.Errorf("invalid NICK: prefix cannot be empty")
		}

		if len(msg.Params) != 1 {
			return fmt.Errorf("invalid NICK: expected 1 parameter, got %d", len(msg.Params))
		}

		oldNick := extractNick(msg.Prefix)
		newNick := msg.Params[0]

		if oldNick == "" {
			return fmt.Errorf("invalid NICK: old nickname cannot be empty")
		}

		if newNick == "" {
			return fmt.Errorf("invalid NICK: new nickname cannot be empty")
		}

		if equalIRC(c.nick, oldNick) {
			c.nick = newNick
		}

		fmt.Printf("[NICK] %s is now known as %s\n", oldNick, newNick)

	// Handle a NOTICE message.
	case msg.Command == "NOTICE":
		if len(msg.Params) != 2 {
			return fmt.Errorf("invalid NOTICE: expected 2 parameters, got %d", len(msg.Params))
		}

		origin := extractNick(msg.Prefix)
		target := msg.Params[0]
		text := msg.Params[1]

		if origin == "" {
			origin = "server"
		}

		if target == "" {
			return fmt.Errorf("invalid NOTICE: target cannot be empty")
		}

		if text == "" {
			return fmt.Errorf("invalid NOTICE: text cannot be empty")
		}

		fmt.Printf("[NOTICE] %s -> %s: %s\n", origin, target, text)

	// Handle a PRIVMSG message.
	case msg.Command == "PRIVMSG":
		if len(msg.Params) != 2 {
			return fmt.Errorf("invalid PRIVMSG: expected 2 parameters, got %d", len(msg.Params))
		}

		origin := extractNick(msg.Prefix)
		target := msg.Params[0]
		text := msg.Params[1]

		if origin == "" {
			origin = "server"
		}

		if target == "" {
			return fmt.Errorf("invalid PRIVMSG: target cannot be empty")
		}

		if text == "" {
			return fmt.Errorf("invalid PRIVMSG: text cannot be empty")
		}

		fmt.Printf("[PRIVMSG] %s -> %s: %s\n", origin, target, text)

	// Handle a QUIT message.
	case msg.Command == "QUIT":
		if msg.Prefix == "" {
			return fmt.Errorf("invalid QUIT: prefix cannot be empty")
		}

		if 1 < len(msg.Params) {
			return fmt.Errorf("invalid QUIT: expected 0 or 1 parameters, got %d", len(msg.Params))
		}

		nick := extractNick(msg.Prefix)

		if nick == "" {
			return fmt.Errorf("invalid QUIT: nickname cannot be empty")
		}

		if len(msg.Params) == 1 && msg.Params[0] != "" {
			fmt.Printf("[QUIT] %s has left IRC (%s)\n", nick, msg.Params[0])
		} else {
			fmt.Printf("[QUIT] %s has left IRC\n", nick)
		}

	// Handle a numeric message.
	case isNumericCommand(msg.Command):
		if msg.Prefix == "" {
			return fmt.Errorf("invalid %s: prefix cannot be empty", msg.Command)
		}

		if len(msg.Params) < 1 {
			return fmt.Errorf("invalid %s: expected at least 1 parameter, got %d", msg.Command, len(msg.Params))
		}

		if msg.Params[0] == "" {
			return fmt.Errorf("invalid %s: target cannot be empty", msg.Command)
		}

		if (!c.registered && msg.Params[0] != "*") || (c.registered && !equalIRC(c.nick, msg.Params[0])) {
			return fmt.Errorf("invalid %s: unexpected target %q", msg.Command, msg.Params[0])
		}

		// Handle an ERR_NOSUCHCHANNEL or ERR_NOTONCHANNEL message.
		if msg.Command == "403" || msg.Command == "442" {
			if len(msg.Params) != 3 {
				return fmt.Errorf("invalid %s: expected 3 parameters, got %d", msg.Command, len(msg.Params))
			}

			if msg.Params[1] == "" {
				return fmt.Errorf("invalid %s: channel cannot be empty", msg.Command)
			}

			if msg.Params[2] == "" {
				return fmt.Errorf("invalid %s: info cannot be empty", msg.Command)
			}

			if equalIRC(c.channel, msg.Params[1]) {
				c.channel = ""
			}
		}

		fmt.Printf("[%s] %s\n", msg.Command, strings.Join(msg.Params[1:], " "))

	// Handle other messages.
	default:
		fmt.Printf("[%s] %s\n", msg.Command, strings.Join(msg.Params, " "))
	}

	return nil
}

// isValidChannel validates an IRC channel name.
func IsValidChannel(channel string) bool {
	if len(channel) < 2 || 50 < len(channel) {
		return false
	}

	if !strings.ContainsRune("#&+!", rune(channel[0])) {
		return false
	}

	return !strings.ContainsAny(channel, " \t\r\n\x00\x07,:")
}

// isValidNick validates an IRC nickname.
func IsValidNick(nick string) bool {
	if len(nick) < 1 || 9 < len(nick) {
		return false
	}

	isLetter := func(r rune) bool {
		return ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z')
	}

	isDigit := func(r rune) bool {
		return '0' <= r && r <= '9'
	}

	isSpecial := func(r rune) bool {
		return strings.ContainsRune("[]\\`_^{|}", r)
	}

	for i, r := range nick {
		if i == 0 {
			if !isLetter(r) && !isSpecial(r) {
				return false
			}
		} else {
			if !isLetter(r) && !isDigit(r) && !isSpecial(r) && r != '-' {
				return false
			}
		}
	}

	return true
}

// extractNick extracts the nickname from an IRC message prefix.
func extractNick(prefix string) string {
	nickAndUser, _, _ := strings.Cut(prefix, "@")
	nick, _, _ := strings.Cut(nickAndUser, "!")

	return nick
}

// normaliseIRC normalizes an IRC nickname or channel name using RFC 2812 case mapping.
func normaliseIRC(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case 'A' <= r && r <= 'Z':
			return r + ('a' - 'A')
		case r == '[':
			return '{'
		case r == ']':
			return '}'
		case r == '\\':
			return '|'
		case r == '~':
			return '^'
		default:
			return r
		}
	}, name)
}

// equalIRC compares two IRC nicknames or channel names using RFC 2812 case mapping.
func equalIRC(a, b string) bool {
	return normaliseIRC(a) == normaliseIRC(b)
}
