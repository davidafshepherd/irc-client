package irc

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestHandleInput(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		input    string
		nick     string
		channel  string
		expected string
		wantErr  bool
	}{
		{
			name:     "join channel",
			input:    "/join #cc",
			nick:     "david",
			channel:  "",
			expected: "JOIN #cc\r\n",
		},
		{
			name:    "join without channel",
			input:   "/join",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "join with too many arguments",
			input:   "/join #cc #golang",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "join while in a channel",
			input:   "/join #golang",
			nick:    "david",
			channel: "#cc",
			wantErr: true,
		},
		{
			name:    "join with invalid channel",
			input:   "/join invalid",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "join with multiple channels",
			input:   "/join #cc,#golang",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:     "part channel",
			input:    "/part",
			nick:     "david",
			channel:  "#cc",
			expected: "PART #cc\r\n",
		},
		{
			name:    "part with too many arguments",
			input:   "/part #cc",
			nick:    "david",
			channel: "#cc",
			wantErr: true,
		},
		{
			name:    "part while not in a channel",
			input:   "/part",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:     "nick",
			input:    "/nick OtherNick",
			nick:     "david",
			channel:  "",
			expected: "NICK OtherNick\r\n",
		},
		{
			name:    "nick without nickname",
			input:   "/nick",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "nick with too many arguments",
			input:   "/nick david OtherNick",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "nick with invalid nickname",
			input:   "/nick 123John",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "nick with current nickname",
			input:   "/nick david",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:     "quit without message",
			input:    "/quit",
			nick:     "david",
			channel:  "",
			expected: "QUIT\r\n",
		},
		{
			name:     "quit with message",
			input:    "/quit Bye bye!",
			nick:     "david",
			channel:  "",
			expected: "QUIT :Bye bye!\r\n",
		},
		{
			name:     "quit with leading and trailing message spaces",
			input:    "/quit   Bye bye!  ",
			nick:     "david",
			channel:  "#cc",
			expected: "QUIT :Bye bye!\r\n",
		},
		{
			name:    "unknown command",
			input:   "/unknown",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:     "send message",
			input:    "Hello everyone!",
			nick:     "david",
			channel:  "#cc",
			expected: "PRIVMSG #cc :Hello everyone!\r\n",
		},
		{
			name:     "send message with leading and trailing spaces",
			input:    "  Hello everyone!  ",
			nick:     "david",
			channel:  "#cc",
			expected: "PRIVMSG #cc :  Hello everyone!  \r\n",
		},
		{
			name:     "send message with punctuation",
			input:    "Hello! @everyone, how's it going?",
			nick:     "david",
			channel:  "#cc",
			expected: "PRIVMSG #cc :Hello! @everyone, how's it going?\r\n",
		},
		{
			name:     "send empty message",
			input:    "",
			nick:     "david",
			channel:  "#cc",
			expected: "",
		},
		{
			name:     "send message with whitespace",
			input:    "   ",
			nick:     "david",
			channel:  "#cc",
			expected: "",
		},
		{
			name:    "send message exceeding IRC length limit",
			input:   strings.Repeat("a", 511),
			nick:    "david",
			channel: "#cc",
			wantErr: true,
		},
		{
			name:    "send message without being in a channel",
			input:   "Hello everyone!",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "input with embedded carriage return",
			input:   "/join #cc\rQUIT",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "input with embedded line feed",
			input:   "/join #cc\nQUIT",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "input with embedded CRLF",
			input:   "/join #cc\r\nQUIT",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
		{
			name:    "input with embedded null character",
			input:   "/join #cc\x00",
			nick:    "david",
			channel: "",
			wantErr: true,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Initialise a client.
			var conn bytes.Buffer
			client := NewClient(&conn, test.nick)
			client.channel = test.channel

			// Handle the user input.
			err := client.HandleInput(test.input)

			if test.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}

			if err != nil && !errors.Is(err, ErrQuit) {
				t.Fatalf("unexpected error: %v", err)
			}

			// Validate that the expected IRC command was sent.
			if got := conn.String(); got != test.expected {
				t.Errorf("expected output %q, got %q", test.expected, got)
			}

			// Validate that the current nick remains unchanged.
			if client.nick != test.nick {
				t.Errorf("expected nick %q, got %q", test.nick, client.nick)
			}

			// Validate that the current channel remains joined.
			if client.channel != test.channel {
				t.Errorf("expected channel %q, got %q", test.channel, client.channel)
			}
		})
	}
}

func TestHandleMessage(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name               string
		message            string
		nick               string
		registered         bool
		channel            string
		expectedNick       string
		expectedRegistered bool
		expectedChannel    string
		expectedOutput     string
		wantErr            bool
	}{
		{
			name:               "successful registration",
			message:            ":server 001 david :Welcome to IRC",
			nick:               "david",
			registered:         false,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "registration updates nickname",
			message:            ":server 001 JohnC :Welcome to IRC",
			nick:               "david",
			registered:         false,
			channel:            "",
			expectedNick:       "JohnC",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "welcome without prefix",
			message:            "001 david :Welcome",
			nick:               "david",
			registered:         false,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: false,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "welcome with incorrect parameter count",
			message:            ":server 001 david",
			nick:               "david",
			registered:         false,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: false,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "ping",
			message:            "PING :irc.example.net",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			expectedOutput:     "PONG :irc.example.net\r\n",
		},
		{
			name:               "ping with incorrect parameter count",
			message:            "PING",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "client joins channel",
			message:            ":david!guest@localhost JOIN :#cc",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "#cc",
		},
		{
			name:               "client with different IRC casing joins channel",
			message:            ":DAVID!guest@localhost JOIN :#cc",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "#cc",
		},
		{
			name:               "another user joins channel",
			message:            ":Alice!guest@localhost JOIN :#cc",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedChannel:    "",
			expectedRegistered: true,
		},
		{
			name:               "join without prefix",
			message:            "JOIN :#cc",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "join without channel",
			message:            ":david!guest@localhost JOIN",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "join with too many parameters",
			message:            ":david!guest@localhost JOIN #cc #golang",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "client leaves channel",
			message:            ":david!guest@localhost PART :#cc",
			nick:               "david",
			registered:         true,
			channel:            "#cc",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "client with different IRC leaves channel",
			message:            ":DAVID!guest@localhost PART :#cc",
			nick:               "david",
			registered:         true,
			channel:            "#cc",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "client leaves channel with different IRC",
			message:            ":david!guest@localhost PART :#CC",
			nick:               "david",
			registered:         true,
			channel:            "#cc",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "another user leaves channel",
			message:            ":Alice!guest@localhost PART :#cc",
			nick:               "david",
			registered:         true,
			channel:            "#cc",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "#cc",
		},
		{
			name:               "part without prefix",
			message:            "PART :#cc",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "part without channel",
			message:            ":david!guest@localhost PART",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "part with too many parameters",
			message:            ":david!guest@localhost PART #cc extra another",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "client changes nickname",
			message:            ":david!guest@localhost NICK :JohnC",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "JohnC",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "client changes nickname with different IRC casing",
			message:            ":DAVID!guest@localhost NICK :JohnC",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "JohnC",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "another user changes nickname",
			message:            ":Alice!guest@localhost NICK :JohnC",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "nick without prefix",
			message:            "NICK :JohnC",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "nick without new nickname",
			message:            ":david!guest@localhost NICK",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "notice",
			message:            ":server NOTICE david :Welcome",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "notice without prefix",
			message:            ":NOTICE david :Welcome",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "notice with incorrect parameter count",
			message:            ":server NOTICE david",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "private message",
			message:            ":server PRIVMSG david :Welcome",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "private message without prefix",
			message:            ":PRIVMSG david :Welcome",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "private message with incorrect parameter count",
			message:            ":server PRIVMSG david",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "client quits with message",
			message:            ":JohnC!~guest@localhost QUIT :Quit: Bye bye!",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "client quits without message",
			message:            ":JohnC!~guest@localhost QUIT",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:            "QUIT without prefix",
			message:         "QUIT :Bye bye!",
			nick:            "david",
			registered:      true,
			channel:         "",
			expectedNick:    "david",
			expectedChannel: "",
			wantErr:         true,
		},
		{
			name:            "QUIT with too many parameters",
			message:         ":JohnC!~guest@localhost QUIT extra :Bye bye!",
			nick:            "david",
			registered:      true,
			channel:         "",
			expectedNick:    "david",
			expectedChannel: "",
			wantErr:         true,
		},
		{
			name:               "no such channel removes channel",
			message:            ":server 403 david #cc :No such channel",
			nick:               "david",
			registered:         true,
			channel:            "#cc",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "no such channel preserves unrelated channels",
			message:            ":server 403 david #cc :No such channel",
			nick:               "david",
			registered:         true,
			channel:            "#golang",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "#golang",
		},
		{
			name:               "not on channel removes channel",
			message:            ":server 442 david #cc :You're not on that channel",
			nick:               "david",
			registered:         true,
			channel:            "#cc",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
		},
		{
			name:               "not on channel preserves unrelated channels",
			message:            ":server 442 david #cc :You're not on that channel",
			nick:               "david",
			registered:         true,
			channel:            "#golang",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "#golang",
		},
		{
			name:               "numeric message with unexpected nickname",
			message:            ":server 403 Alice #cc :No such channel",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
		{
			name:               "numeric message with invalid parameter count",
			message:            ":server 403 david #cc",
			nick:               "david",
			registered:         true,
			channel:            "",
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannel:    "",
			wantErr:            true,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Initialise the client.
			var conn bytes.Buffer
			client := NewClient(&conn, test.nick)
			client.registered = test.registered
			client.channel = test.channel

			// Parse the IRC message.
			msg, err := ParseMessage(test.message)
			if err != nil {
				t.Fatalf("unexpected parsing error: %v", err)
			}

			// Handle the IRC message.
			err = client.HandleMessage(msg)

			if test.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Validate the client's nickname.
			if client.nick != test.expectedNick {
				t.Errorf("expected nick %q, got %q", test.expectedNick, client.nick)
			}

			// Validate the client's registration status.
			if client.registered != test.expectedRegistered {
				t.Errorf("expected registered %v, got %v", test.expectedRegistered, client.registered)
			}

			// Validate the client's joined channel.
			if client.channel != test.expectedChannel {
				t.Errorf("expected channel %q, got %q", test.expectedChannel, client.channel)
			}

			// Validate that the expected IRC command was sent.
			if got := conn.String(); got != test.expectedOutput {
				t.Errorf("expected output %q, got %q", test.expectedOutput, got)
			}
		})
	}
}

func TestIsValidChannel(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		channel  string
		expected bool
	}{
		{
			name:     "valid ampersand channel",
			channel:  "&local",
			expected: true,
		},
		{
			name:     "valid hash channel",
			channel:  "#golang",
			expected: true,
		},
		{
			name:     "valid plus channel",
			channel:  "+local",
			expected: true,
		},
		{
			name:     "valid exclamation channel",
			channel:  "!channel",
			expected: true,
		},
		{
			name:     "channel with numbers",
			channel:  "#channel123",
			expected: true,
		},
		{
			name:     "channel with hyphen",
			channel:  "#my-channel",
			expected: true,
		},
		{
			name:     "channel with underscore",
			channel:  "#my_channel",
			expected: true,
		},
		{
			name:     "channel too short",
			channel:  "#",
			expected: false,
		},
		{
			name:     "channel too long",
			channel:  "#" + strings.Repeat("a", 50),
			expected: false,
		},
		{
			name:     "missing prefix",
			channel:  "golang",
			expected: false,
		},
		{
			name:     "invalid prefix",
			channel:  "@golang",
			expected: false,
		},
		{
			name:     "empty channel",
			channel:  "",
			expected: false,
		},
		{
			name:     "contains whitespace",
			channel:  "#go lang",
			expected: false,
		},
		{
			name:     "contains comma",
			channel:  "#go,lang",
			expected: false,
		},
		{
			name:     "contains colon",
			channel:  "#go:lang",
			expected: false,
		},
		{
			name:     "contains null",
			channel:  "#go\x00lang",
			expected: false,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := IsValidChannel(test.channel)

			if got != test.expected {
				t.Errorf("expected %v, got %v", test.expected, got)
			}
		})
	}
}

func TestIsValidNick(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		nick     string
		expected bool
	}{
		{
			name:     "valid nickname",
			nick:     "JohnC",
			expected: true,
		},
		{
			name:     "valid nickname with numbers",
			nick:     "John123",
			expected: true,
		},
		{
			name:     "valid nickname with hyphen",
			nick:     "John-C",
			expected: true,
		},
		{
			name:     "valid nickname with special characters",
			nick:     "[John]",
			expected: true,
		},
		{
			name:     "empty nickname",
			nick:     "",
			expected: false,
		},
		{
			name:     "nickname exceeding maximum length",
			nick:     "abcdefghijklmnopqrstuvwxyz12345",
			expected: false,
		},
		{
			name:     "nickname starting with number",
			nick:     "123John",
			expected: false,
		},
		{
			name:     "nickname starting with hyphen",
			nick:     "-John",
			expected: false,
		},
		{
			name:     "nickname containing spaces",
			nick:     "John C",
			expected: false,
		},
		{
			name:     "nickname containing invalid characters",
			nick:     "John!",
			expected: false,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := IsValidNick(test.nick)

			if got != test.expected {
				t.Errorf("expected %v, got %v", test.expected, got)
			}
		})
	}
}

func TestExtractNick(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		prefix   string
		expected string
	}{
		{
			name:     "nickname only",
			prefix:   "david",
			expected: "david",
		},
		{
			name:     "nickname with username",
			prefix:   "david!guest",
			expected: "david",
		},
		{
			name:     "nickname with username and host",
			prefix:   "david!guest@localhost",
			expected: "david",
		},
		{
			name:     "server prefix",
			prefix:   "irc.example.net",
			expected: "irc.example.net",
		},
		{
			name:     "empty prefix",
			prefix:   "",
			expected: "",
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := extractNick(test.prefix)

			if got != test.expected {
				t.Errorf("expected %q, got %q", test.expected, got)
			}
		})
	}
}

func TestNormaliseIRC(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "uppercase",
			input:    "DAVID",
			expected: "david",
		},
		{
			name:     "lowercase",
			input:    "david",
			expected: "david",
		},
		{
			name:     "mixed case",
			input:    "David",
			expected: "david",
		},
		{
			name:     "square brackets",
			input:    "[test]",
			expected: "{test}",
		},
		{
			name:     "backslash",
			input:    "\\test",
			expected: "|test",
		},
		{
			name:     "caret",
			input:    "test~",
			expected: "test^",
		},
		{
			name:     "multiple special characters",
			input:    "ABC[DEF]\\~",
			expected: "abc{def}|^",
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got := normaliseIRC(test.input)

			if got != test.expected {
				t.Errorf("expected %q, got %q", test.expected, got)
			}
		})
	}
}

func TestEqualIRC(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		a        string
		b        string
		expected bool
	}{
		{
			name:     "same strings",
			a:        "david",
			b:        "david",
			expected: true,
		},
		{
			name:     "different casing",
			a:        "DAVID",
			b:        "david",
			expected: true,
		},
		{
			name:     "mixed casing",
			a:        "DaViD",
			b:        "dAvId",
			expected: true,
		},
		{
			name:     "square and curly brackets",
			a:        "[test]",
			b:        "{test}",
			expected: true,
		},
		{
			name:     "backslash and pipe",
			a:        "\\test",
			b:        "|test",
			expected: true,
		},
		{
			name:     "caret and tilde",
			a:        "test~",
			b:        "test^",
			expected: true,
		},
		{
			name:     "different strings",
			a:        "david",
			b:        "alice",
			expected: false,
		},
		{
			name:     "different lengths",
			a:        "david",
			b:        "david1",
			expected: false,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := equalIRC(test.a, test.b)

			if got != test.expected {
				t.Errorf("expected %v, got %v", test.expected, got)
			}
		})
	}
}
