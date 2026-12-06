package codec_test

import (
	"errors"
	"reflect"
	"testing"

	"example.com/kv/codec"
)

func TestParse(t *testing.T) {
	tests := []struct {
		line    string
		want    codec.Command
		wantErr error
	}{
		{"GET a", codec.Get{Key: "a"}, nil},
		{"  SET  a   1 ", codec.Set{Key: "a", Value: "1"}, nil},
		{"DEL a", codec.Erase{Key: "a"}, nil},
		{"", nil, codec.ErrEmpty},
		{"PUT a 1", nil, codec.ErrUnknownVerb},
		{"GET", nil, codec.ErrWrongArity},
		{"SET a", nil, codec.ErrWrongArity},
		{"get a", nil, codec.ErrUnknownVerb},
	}
	for _, tt := range tests {
		got, err := codec.Parse(tt.line)
		if !errors.Is(err, tt.wantErr) || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Parse(%q) = %v, %v; want %v, %v", tt.line, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		reply codec.Reply
		want  string
	}{
		{codec.Reply{Status: codec.OK}, "OK"},
		{codec.Reply{Status: codec.OK, Body: "1"}, "OK 1"},
		{codec.Reply{Status: codec.NotFound}, "NOT_FOUND"},
		{codec.Reply{Status: codec.Full}, "FULL"},
		{codec.Reply{Status: codec.BadRequest}, "BAD_REQUEST"},
	}
	for _, tt := range tests {
		if got := codec.Format(tt.reply); got != tt.want {
			t.Errorf("Format(%+v) = %q; want %q", tt.reply, got, tt.want)
		}
	}
}
