package main

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestServe(t *testing.T) {
	longest := strings.Repeat("a", maxLine)
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{"one reply per line", "SET a 1\nGET a\nDEL b\n", "OK\nOK 1\nNOT_FOUND\n", nil},
		{"last line without newline", "SET a 1", "OK\n", nil},
		{"longest line still answered", longest + "\n", "BAD_REQUEST\n", nil},
		{"longer line ends the session", "SET a 1\n" + longest + "a\nGET a\n", "OK\n", bufio.ErrTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := serve(strings.NewReader(tt.in), &out)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
			if out.String() != tt.want {
				t.Errorf("output = %q, want %q", out.String(), tt.want)
			}
		})
	}
}
