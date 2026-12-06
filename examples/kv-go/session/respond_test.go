package session_test

import (
	"slices"
	"testing"

	"example.com/kv/codec"
	"example.com/kv/session"
	"example.com/kv/store"
)

func TestRespond(t *testing.T) {
	ok := codec.Reply{Status: codec.OK}
	tests := []struct {
		name  string
		lines []string
		want  []codec.Reply
	}{
		{"set then get", []string{"SET a 1", "GET a"}, []codec.Reply{ok, {Status: codec.OK, Body: "1"}}},
		{"missing key", []string{"GET a"}, []codec.Reply{{Status: codec.NotFound}}},
		{"store full becomes FULL", []string{"SET a 1", "SET b 2"}, []codec.Reply{ok, {Status: codec.Full}}},
		{"delete then get", []string{"SET a 1", "DEL a", "GET a"}, []codec.Reply{ok, ok, {Status: codec.NotFound}}},
		{"unparsable line", []string{"HELLO"}, []codec.Reply{{Status: codec.BadRequest}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := store.New(1)
			var got []codec.Reply
			for _, line := range tt.lines {
				got = append(got, session.Respond(table, line))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("replies %v; want %v", got, tt.want)
			}
		})
	}
}
