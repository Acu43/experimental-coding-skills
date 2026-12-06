// Package session answers protocol lines against a table. It is the one place where store errors
// become protocol statuses. It does no I/O.
package session

import (
	"errors"
	"fmt"

	"example.com/kv/codec"
	"example.com/kv/store"
)

// Respond answers one line of protocol text against the table. Every line gets a reply.
func Respond(table *store.Table, line string) codec.Reply {
	cmd, err := codec.Parse(line)
	if err != nil {
		return codec.Reply{Status: codec.BadRequest}
	}
	return run(table, cmd)
}

func run(table *store.Table, cmd codec.Command) codec.Reply {
	switch c := cmd.(type) {
	case codec.Get:
		return get(table, c.Key)
	case codec.Set:
		return result(table.Put(c.Key, c.Value))
	case codec.Erase:
		return result(table.Erase(c.Key))
	default:
		panic(fmt.Sprintf("session: unhandled command %T", cmd))
	}
}

func get(table *store.Table, key string) codec.Reply {
	value, err := table.Find(key)
	if err != nil {
		return failed(err)
	}
	return codec.Reply{Status: codec.OK, Body: value}
}

func result(err error) codec.Reply {
	if err != nil {
		return failed(err)
	}
	return codec.Reply{Status: codec.OK}
}

func failed(err error) codec.Reply { return codec.Reply{Status: status(err)} }

// status is the one place a store error becomes protocol vocabulary.
func status(err error) codec.Status {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return codec.NotFound
	case errors.Is(err, store.ErrFull):
		return codec.Full
	default:
		panic(fmt.Sprintf("session: unhandled store error %v", err))
	}
}
