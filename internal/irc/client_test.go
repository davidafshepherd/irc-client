package irc

import (
	"bytes"
	"strings"
	"testing"
)

func TestHandleInput(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		input    string
		channels []string
		expected string
		wantErr  bool
	}{
		{
			name:     "join channel",
			input:    "/join #cc",
			expected: "JOIN #cc\r\n",
		},
		{
			name:     "join another channel",
			input:    "/join #golang",
			channels: []string{"#cc"},
			expected: "JOIN #golang\r\n",
		},
		{
			name:    "join without channel",
			input:   "/join",
			wantErr: true,
		},
		{
			name:    "join with too many arguments",
			input:   "/join #cc #golang",
			wantErr: true,
		},
		{
			name:    "join with invalid channel",
			input:   "/join invalid",
			wantErr: true,
		},
		{
			name:    "join with multiple channels",
			input:   "/join #cc,#golang",
			wantErr: true,
		},
		{
			name:     "join while already in channel",
			input:    "/join #cc",
			channels: []string{"#cc"},
			wantErr:  true,
		},
		{
			name:     "join while already in channel with different IRC casing",
			input:    "/join #CC",
			channels: []string{"#cc"},
			wantErr:  true,
		},
		{
			name:     "part channel",
			input:    "/part #cc",
			channels: []string{"#cc"},
			expected: "PART #cc\r\n",
		},
		{
			name:     "part channel with different IRC casing",
			input:    "/part #CC",
			channels: []string{"#cc"},
			expected: "PART #CC\r\n",
		},
		{
			name:     "part one of multiple channels",
			input:    "/part #cc",
			channels: []string{"#cc", "#golang"},
			expected: "PART #cc\r\n",
		},
		{
			name:    "part without channel",
			input:   "/part",
			wantErr: true,
		},
		{
			name:     "part with too many arguments",
			input:    "/part #cc #golang",
			channels: []string{"#cc"},
			wantErr:  true,
		},
		{
			name:    "part with invalid channel",
			input:   "/part invalid",
			wantErr: true,
		},
		{
			name:    "part with multiple channels",
			input:   "/part #cc,#golang",
			wantErr: true,
		},
		{
			name:    "part while not in channel",
			input:   "/part #cc",
			wantErr: true,
		},
		{
			name:     "nick",
			input:    "/nick OtherNick",
			expected: "NICK OtherNick\r\n",
		},
		{
			name:    "nick without nickname",
			input:   "/nick",
			wantErr: true,
		},
		{
			name:    "nick with too many arguments",
			input:   "/nick david OtherNick",
			wantErr: true,
		},
		{
			name:    "nick with invalid nickname",
			input:   "/nick 123John",
			wantErr: true,
		},
		{
			name:    "nick with current nickname",
			input:   "/nick david",
			wantErr: true,
		},
		{
			name:    "unknown command",
			input:   "/unknown",
			wantErr: true,
		},
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace input",
			input: "   ",
		},
		{
			name:    "input with embedded carriage return",
			input:   "/join #cc\rQUIT",
			wantErr: true,
		},
		{
			name:    "input with embedded line feed",
			input:   "/join #cc\nQUIT",
			wantErr: true,
		},
		{
			name:    "input with embedded CRLF",
			input:   "/join #cc\r\nQUIT",
			wantErr: true,
		},
		{
			name:    "input with embedded null character",
			input:   "/join #cc\x00",
			wantErr: true,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Initialise a client.
			var conn bytes.Buffer
			client := NewClient(&conn, "david")

			// Initialise the client's channel map.
			for _, channel := range test.channels {
				client.channels[channel] = true
			}

			// Handle the user input.
			err := client.HandleInput(test.input)

			if test.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Validate that the expected IRC command was sent.
			if got := conn.String(); got != test.expected {
				t.Errorf("expected output %q, got %q", test.expected, got)
			}

			// Validate that the number of joined channels has not changed.
			if len(client.channels) != len(test.channels) {
				t.Errorf("expected %d channels, got %d", len(test.channels), len(client.channels))
			}

			// Validate that all previously joined channels remain joined.
			for _, channel := range test.channels {
				if !client.channels[channel] {
					t.Errorf("expected channel %q to remain joined", channel)
				}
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
		channels           []string
		expectedNick       string
		expectedRegistered bool
		expectedChannels   []string
		expectedOutput     string
		wantErr            bool
	}{
		{
			name:               "successful registration",
			message:            ":server 001 david :Welcome to IRC",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: true,
		},
		{
			name:               "registration updates nickname",
			message:            ":server 001 JohnC :Welcome to IRC",
			nick:               "david",
			registered:         false,
			expectedNick:       "JohnC",
			expectedRegistered: true,
		},
		{
			name:         "notice",
			message:      ":server NOTICE david :Welcome",
			nick:         "david",
			expectedNick: "david",
		},
		{
			name:           "ping",
			message:        "PING :irc.example.net",
			nick:           "david",
			expectedNick:   "david",
			expectedOutput: "PONG :irc.example.net\r\n",
		},
		{
			name:             "client joins channel",
			message:          ":david!guest@localhost JOIN :#cc",
			nick:             "david",
			channels:         []string{},
			expectedNick:     "david",
			expectedChannels: []string{"#cc"},
		},
		{
			name:             "client joins channel with different IRC casing",
			message:          ":david!guest@localhost JOIN :#CC",
			nick:             "david",
			channels:         []string{},
			expectedNick:     "david",
			expectedChannels: []string{"#cc"},
		},
		{
			name:             "client joins another channel",
			message:          ":david!guest@localhost JOIN :#golang",
			nick:             "david",
			channels:         []string{"#cc"},
			expectedNick:     "david",
			expectedChannels: []string{"#cc", "#golang"},
		},
		{
			name:               "another user joins channel",
			message:            ":Alice!guest@localhost JOIN :#cc",
			nick:               "david",
			registered:         true,
			expectedNick:       "david",
			expectedRegistered: true,
		},
		{
			name:             "client leaves channel",
			message:          ":david!guest@localhost PART :#cc",
			nick:             "david",
			channels:         []string{"#cc"},
			expectedNick:     "david",
			expectedChannels: []string{},
		},
		{
			name:             "client leaves channel with different IRC casing",
			message:          ":david!guest@localhost PART :#CC",
			nick:             "david",
			channels:         []string{"#cc"},
			expectedNick:     "david",
			expectedChannels: []string{},
		},
		{
			name:             "client leaves one of multiple channels",
			message:          ":david!guest@localhost PART :#cc",
			nick:             "david",
			channels:         []string{"#cc", "#golang"},
			expectedNick:     "david",
			expectedChannels: []string{"#golang"},
		},
		{
			name:               "another user leaves channel",
			message:            ":Alice!guest@localhost PART :#cc",
			nick:               "david",
			registered:         true,
			channels:           []string{"#cc"},
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannels:   []string{"#cc"},
		},
		{
			name:         "client changes nickname",
			message:      ":david!guest@localhost NICK :JohnC",
			nick:         "david",
			expectedNick: "JohnC",
		},
		{
			name:               "client changes nickname with different IRC casing",
			message:            ":DAVID!guest@localhost NICK :JohnC",
			nick:               "david",
			registered:         true,
			expectedNick:       "JohnC",
			expectedRegistered: true,
		},
		{
			name:               "another user changes nickname",
			message:            ":Alice!guest@localhost NICK :JohnC",
			nick:               "david",
			registered:         true,
			expectedNick:       "david",
			expectedRegistered: true,
		},
		{
			name:               "no such channel removes channel",
			message:            ":server 403 david #cc :No such channel",
			nick:               "david",
			registered:         true,
			channels:           []string{"#cc"},
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannels:   []string{},
		},
		{
			name:               "not on channel removes channel",
			message:            ":server 442 david #cc :You're not on that channel",
			nick:               "david",
			registered:         true,
			channels:           []string{"#cc"},
			expectedNick:       "david",
			expectedRegistered: true,
			expectedChannels:   []string{},
		},
		{
			name:               "numeric message preserves unrelated channels",
			message:            ":server 403 david #cc :No such channel",
			nick:               "david",
			registered:         true,
			channels:           []string{"#cc", "#golang"},
			expectedNick:       "david",
			expectedChannels:   []string{"#golang"},
			expectedRegistered: true,
		},
		{
			name:               "welcome without prefix",
			message:            "001 david :Welcome",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "welcome with incorrect parameter count",
			message:            ":server 001 david",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "notice with incorrect parameter count",
			message:            ":server NOTICE david",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "ping with incorrect parameter count",
			message:            "PING",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "join without prefix",
			message:            "JOIN :#cc",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "join without channel",
			message:            ":david!guest@localhost JOIN",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "join with too many parameters",
			message:            ":david!guest@localhost JOIN #cc #golang",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "part without prefix",
			message:            "PART :#cc",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "part without channel",
			message:            ":david!guest@localhost PART",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "part with too many parameters",
			message:            ":david!guest@localhost PART #cc extra another",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "nick without prefix",
			message:            "NICK :JohnC",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "nick without new nickname",
			message:            ":david!guest@localhost NICK",
			nick:               "david",
			registered:         false,
			expectedNick:       "david",
			expectedRegistered: false,
			wantErr:            true,
		},
		{
			name:               "numeric message with unexpected nickname",
			message:            ":server 403 Alice #cc :No such channel",
			nick:               "david",
			registered:         true,
			expectedNick:       "david",
			expectedRegistered: true,
			wantErr:            true,
		},
		{
			name:               "numeric message with invalid parameter count",
			message:            ":server 403 david #cc",
			nick:               "david",
			registered:         true,
			expectedNick:       "david",
			expectedRegistered: true,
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

			// Initialise the client's channel map.
			for _, channel := range test.channels {
				client.channels[channel] = true
			}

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

			// Validate that the expected IRC command was sent.
			if got := conn.String(); got != test.expectedOutput {
				t.Errorf("expected output %q, got %q", test.expectedOutput, got)
			}

			// Validate the client's nickname.
			if client.nick != test.expectedNick {
				t.Errorf("expected nick %q, got %q", test.expectedNick, client.nick)
			}

			// Validate the client's registration status.
			if client.registered != test.expectedRegistered {
				t.Errorf("expected registered %v, got %v", test.expectedRegistered, client.registered)
			}

			// Validate the number of channels the client has joined.
			if len(client.channels) != len(test.expectedChannels) {
				t.Errorf("expected %d channels, got %d", len(test.expectedChannels), len(client.channels))
			}

			// Validate the channels the client has joined.
			for _, channel := range test.expectedChannels {
				if !client.channels[channel] {
					t.Errorf("expected channel %q to be joined", channel)
				}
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
