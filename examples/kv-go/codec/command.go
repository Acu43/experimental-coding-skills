// Package codec holds the protocol's words: it parses a line into a Command and formats a Reply.
// It does no I/O.
package codec

import (
	"errors"
	"strings"
)

// Get, Set and Erase are plain records with no invariant, so their fields are exported.
type (
	Get   struct{ Key string }
	Set   struct{ Key, Value string }
	Erase struct{ Key string }
)

// Command is one of Get, Set or Erase.
type Command interface{ isCommand() }

func (Get) isCommand()   {}
func (Set) isCommand()   {}
func (Erase) isCommand() {}

// The ways a line can fail to parse.
var (
	ErrEmpty       = errors.New("codec: empty line")
	ErrUnknownVerb = errors.New("codec: unknown verb")
	ErrWrongArity  = errors.New("codec: wrong number of arguments")
)

type verb struct {
	arity int
	build func(args []string) Command
}

var verbs = map[string]verb{
	"GET": {1, func(a []string) Command { return Get{Key: a[0]} }},
	"SET": {2, func(a []string) Command { return Set{Key: a[0], Value: a[1]} }},
	"DEL": {1, func(a []string) Command { return Erase{Key: a[0]} }},
}

// Parse turns one line of protocol text into a Command.
func Parse(line string) (Command, error) {
	words := strings.Fields(line)
	if len(words) == 0 {
		return nil, ErrEmpty
	}

	v, known := verbs[words[0]]
	if !known {
		return nil, ErrUnknownVerb
	}

	args := words[1:]
	if len(args) != v.arity {
		return nil, ErrWrongArity
	}
	return v.build(args), nil
}
