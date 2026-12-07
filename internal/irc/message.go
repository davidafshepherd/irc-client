package irc

import (
	"fmt"
	"strings"
)

// Message represents an IRC message.
type Message struct {
	Prefix  string
	Command string
	Params  []string
}

// ParseMessage parses an IRC message.
func ParseMessage(message string) (Message, error) {
	var msg Message

	// Remove the trailing CRLF from the message.
	message = strings.TrimSuffix(message, "\r\n")

	// Validate the message length.
	if 510 < len(message) {
		return msg, fmt.Errorf("IRC message exceeds maximum length of 512 bytes")
	}

	// Validate the message characters.
	if strings.ContainsAny(message, "\r\n\x00") {
		return msg, fmt.Errorf("IRC message contains invalid characters")
	}

	// Extract the optional prefix.
	if strings.HasPrefix(message, ":") {
		prefix, remaining, found := strings.Cut(message[1:], " ")

		if prefix == "" || !found {
			return msg, fmt.Errorf("invalid IRC message prefix: %q", prefix)
		}

		msg.Prefix = prefix
		message = strings.TrimLeft(remaining, " ")
	}

	// Extract the command.
	command, remaining, _ := strings.Cut(message, " ")

	if !isValidCommand(command) {
		return msg, fmt.Errorf("invalid IRC message command: %q", command)
	}

	msg.Command = strings.ToUpper(command)
	message = remaining

	// Extract the parameters.
	for {
		message = strings.TrimLeft(message, " ")

		// Break the loop if no more parameters are present.
		if message == "" {
			break
		}

		// Extract a trailing parameter if a leading colon is present.
		if strings.HasPrefix(message, ":") {
			msg.Params = append(msg.Params, message[1:])
			break
		}

		// Extract a trailing parameter if it is the last parameter.
		if len(msg.Params) == 14 {
			msg.Params = append(msg.Params, message)
			break
		}

		// Extract a middle parameter if no leading colon is present.
		param, remaining, _ := strings.Cut(message, " ")
		msg.Params = append(msg.Params, param)
		message = remaining
	}

	return msg, nil
}

// isValidCommand validates an IRC message command.
func isValidCommand(command string) bool {
	if command == "" {
		return false
	}

	isLetters := true
	isDigits := true

	for _, c := range command {
		if !('A' <= c && c <= 'Z' || 'a' <= c && c <= 'z') {
			isLetters = false
		}

		if !('0' <= c && c <= '9') {
			isDigits = false
		}
	}

	return isLetters || (isDigits && len(command) == 3)
}

// isNumeric checks if an IRC message command is numeric.
func isNumericCommand(command string) bool {
	if len(command) != 3 {
		return false
	}

	for _, digit := range command {
		if digit < '0' || '9' < digit {
			return false
		}
	}

	return true
}
