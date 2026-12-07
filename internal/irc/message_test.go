package irc

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseMessage(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		message  string
		expected Message
		wantErr  bool
	}{
		{
			name:    "IRC message with CRLF",
			message: "PING :server\r\n",
			expected: Message{
				Command: "PING",
				Params:  []string{"server"},
			},
		},
		{
			name:    "IRC message with ping command",
			message: "PING :irc.example.net",
			expected: Message{
				Command: "PING",
				Params:  []string{"irc.example.net"},
			},
		},
		{
			name:    "IRC message with ping command and no trailing colon",
			message: "PING irc.example.net",
			expected: Message{
				Command: "PING",
				Params:  []string{"irc.example.net"},
			},
		},
		{
			name:    "IRC message with numeric command",
			message: ":*.freenode.net 353 david = #cc :@david",
			expected: Message{
				Prefix:  "*.freenode.net",
				Command: "353",
				Params:  []string{"david", "=", "#cc", "@david"},
			},
		},
		{
			name:    "IRC message with notice command",
			message: ":*.freenode.net NOTICE david :*** Ident lookup timed out, using ~guest instead.",
			expected: Message{
				Prefix:  "*.freenode.net",
				Command: "NOTICE",
				Params:  []string{"david", "*** Ident lookup timed out, using ~guest instead."},
			},
		},
		{
			name:    "IRC message with mode command",
			message: ":david!~guest@freenode-kge.qup.pic9tt.IP MODE david :+wRix",
			expected: Message{
				Prefix:  "david!~guest@freenode-kge.qup.pic9tt.IP",
				Command: "MODE",
				Params:  []string{"david", "+wRix"},
			},
		},
		{
			name:    "IRC message with join command",
			message: ":david!~guest@freenode-kge.qup.pic9tt.IP JOIN :#cc",
			expected: Message{
				Prefix:  "david!~guest@freenode-kge.qup.pic9tt.IP",
				Command: "JOIN",
				Params:  []string{"#cc"},
			},
		},
		{
			name:    "IRC message with part command",
			message: ":david!~guest@freenode-kge.qup.pic9tt.IP PART :#cc",
			expected: Message{
				Prefix:  "david!~guest@freenode-kge.qup.pic9tt.IP",
				Command: "PART",
				Params:  []string{"#cc"},
			},
		},
		{
			name:    "IRC message with nick command",
			message: ":Guest4454!~guest@freenode-kge.qup.pic9tt.IP NICK :JohnC",
			expected: Message{
				Prefix:  "Guest4454!~guest@freenode-kge.qup.pic9tt.IP",
				Command: "NICK",
				Params:  []string{"JohnC"},
			},
		},
		{
			name:    "IRC message with no parameters",
			message: "QUIT",
			expected: Message{
				Command: "QUIT",
			},
		},
		{
			name:    "IRC message with empty trailing parameter",
			message: "NOTICE * :",
			expected: Message{
				Command: "NOTICE",
				Params:  []string{"*", ""},
			},
		},
		{
			name:    "IRC message with trailing parameter containing spaces",
			message: "NOTICE * :  Hello world  ",
			expected: Message{
				Command: "NOTICE",
				Params:  []string{"*", "  Hello world  "},
			},
		},
		{
			name:    "IRC message with trailing parameter containing colons",
			message: "NOTICE * :The time is 12:30",
			expected: Message{
				Command: "NOTICE",
				Params:  []string{"*", "The time is 12:30"},
			},
		},
		{
			name:    "IRC message with maximum parameters",
			message: "CMD a b c d e f g h i j k l m n o",
			expected: Message{
				Command: "CMD",
				Params: []string{
					"a", "b", "c", "d", "e",
					"f", "g", "h", "i", "j",
					"k", "l", "m", "n", "o",
				},
			},
		},
		{
			name:    "IRC message with fifteenth parameter with colon",
			message: "CMD a b c d e f g h i j k l m n :hello world",
			expected: Message{
				Command: "CMD",
				Params: []string{
					"a", "b", "c", "d", "e",
					"f", "g", "h", "i", "j",
					"k", "l", "m", "n", "hello world",
				},
			},
		},
		{
			name:    "IRC message with fifteenth parameter without colon",
			message: "CMD a b c d e f g h i j k l m n hello world",
			expected: Message{
				Command: "CMD",
				Params: []string{
					"a", "b", "c", "d", "e",
					"f", "g", "h", "i", "j",
					"k", "l", "m", "n", "hello world",
				},
			},
		},
		{
			name:    "IRC message below maximum length",
			message: "PING :" + strings.Repeat("a", 503),
			expected: Message{
				Command: "PING",
				Params:  []string{strings.Repeat("a", 503)},
			},
		},
		{
			name:    "IRC message with exact maximum length",
			message: "PING :" + strings.Repeat("a", 504),
			expected: Message{
				Command: "PING",
				Params:  []string{strings.Repeat("a", 504)},
			},
		},
		{
			name:    "IRC message with maximum length and CRLF",
			message: "PING :" + strings.Repeat("a", 504) + "\r\n",
			expected: Message{
				Command: "PING",
				Params:  []string{strings.Repeat("a", 504)},
			},
		},
		{
			name:    "IRC message that exceeds maximum length",
			message: "PING :" + strings.Repeat("a", 505),
			wantErr: true,
		},
		{
			name:    "IRC message that exceeds maximum length with CRLF",
			message: "PING :" + strings.Repeat("a", 505) + "\r\n",
			wantErr: true,
		},
		{
			name:    "IRC message with empty message",
			message: "",
			wantErr: true,
		},
		{
			name:    "IRC message with whitespace only",
			message: "   ",
			wantErr: true,
		},
		{
			name:    "IRC message with empty prefix",
			message: ": PING",
			wantErr: true,
		},
		{
			name:    "IRC message with prefix and no command",
			message: ":server",
			wantErr: true,
		},
		{
			name:    "IRC message with prefix and missing command",
			message: ":server ",
			wantErr: true,
		},
		{
			name:    "IRC message with invalid command",
			message: "PING1 :server",
			wantErr: true,
		},
		{
			name:    "IRC message with embedded null character",
			message: "PING :hello\x00world",
			wantErr: true,
		},
		{
			name:    "IRC message with embedded carriage return",
			message: "PING :hello\rworld",
			wantErr: true,
		},
		{
			name:    "IRC message with embedded line feed",
			message: "PING :hello\nworld",
			wantErr: true,
		},
		{
			name:    "IRC message with embedded CRLF",
			message: "PING :hello\r\nworld",
			wantErr: true,
		},
		{
			name:    "IRC message with multiple CRLF terminators",
			message: "PING :server\r\n\r\n",
			wantErr: true,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseMessage(test.message)

			if test.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, test.expected) {
				t.Errorf("expected %+v, got %+v", test.expected, got)
			}
		})
	}
}

func TestIsValidCommand(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		command  string
		expected bool
	}{
		{
			name:     "empty command",
			command:  "",
			expected: false,
		},
		{
			name:     "numeric command",
			command:  "433",
			expected: true,
		},
		{
			name:     "uppercase command",
			command:  "PING",
			expected: true,
		},
		{
			name:     "lowercase command",
			command:  "ping",
			expected: true,
		},
		{
			name:     "mixed case command",
			command:  "PrivMsg",
			expected: true,
		},
		{
			name:     "single letter command",
			command:  "A",
			expected: true,
		},
		{
			name:     "numeric command with leading zeros",
			command:  "001",
			expected: true,
		},
		{
			name:     "minimum numeric command",
			command:  "000",
			expected: true,
		},
		{
			name:     "maximum numeric command",
			command:  "999",
			expected: true,
		},
		{
			name:     "single digit command",
			command:  "1",
			expected: false,
		},
		{
			name:     "two digit command",
			command:  "01",
			expected: false,
		},
		{
			name:     "four digit command",
			command:  "1234",
			expected: false,
		},
		{
			name:     "command starting with digits",
			command:  "1PING",
			expected: false,
		},
		{
			name:     "command ending with digits",
			command:  "PING1",
			expected: false,
		},
		{
			name:     "three character alphanumeric command",
			command:  "A12",
			expected: false,
		},
		{
			name:     "command containing spaces",
			command:  "PING PONG",
			expected: false,
		},
		{
			name:     "command containing tab",
			command:  "PING\t",
			expected: false,
		},
		{
			name:     "command containing punctuation",
			command:  "PRIV-MSG",
			expected: false,
		},
		{
			name:     "command containing non-ASCII letters",
			command:  "PÍNG",
			expected: false,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := isValidCommand(test.command)

			if got != test.expected {
				t.Errorf("expected %+v, got %+v", test.expected, got)
			}
		})
	}
}

func TestIsNumericCommand(t *testing.T) {
	// Construct the tests.
	tests := []struct {
		name     string
		command  string
		expected bool
	}{
		{
			name:     "minimum numeric command",
			command:  "000",
			expected: true,
		},
		{
			name:     "maximum numeric command",
			command:  "999",
			expected: true,
		},
		{
			name:     "numeric command with leading zeros",
			command:  "001",
			expected: true,
		},
		{
			name:     "numeric command",
			command:  "433",
			expected: true,
		},
		{
			name:     "empty command",
			command:  "",
			expected: false,
		},
		{
			name:     "single digit command",
			command:  "1",
			expected: false,
		},
		{
			name:     "two digit command",
			command:  "01",
			expected: false,
		},
		{
			name:     "four digit command",
			command:  "1234",
			expected: false,
		},
		{
			name:     "command with uppercase letters",
			command:  "ABC",
			expected: false,
		},
		{
			name:     "command with lowercase letters",
			command:  "abc",
			expected: false,
		},
		{
			name:     "numeric command with a letter",
			command:  "12A",
			expected: false,
		},
		{
			name:     "numeric command with a space",
			command:  "1 2",
			expected: false,
		},
		{
			name:     "numeric command with punctuation",
			command:  "1.2",
			expected: false,
		},
	}

	// Run the tests.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := isNumericCommand(test.command)

			if got != test.expected {
				t.Errorf("expected %v, got %v", test.expected, got)
			}
		})
	}
}
