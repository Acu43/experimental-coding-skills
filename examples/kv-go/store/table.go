// Package store holds a bounded key-value table. It does no I/O.
package store

import "errors"

// The ways a table operation can fail.
var (
	ErrNotFound = errors.New("store: key not found")
	ErrFull     = errors.New("store: table full")
)

// Table is a bounded key-value table. Invariant: Len() <= Cap().
// The zero value is not usable; create one with New.
type Table struct {
	capacity int
	entries  map[string]string
}

// New returns an empty table that holds at most capacity keys. A negative capacity is a caller's bug and
// panics, as it does for make.
func New(capacity int) *Table {
	if capacity < 0 {
		panic("store: negative capacity")
	}
	return &Table{capacity: capacity, entries: make(map[string]string)}
}

// Find returns the value stored under key, or ErrNotFound.
func (t *Table) Find(key string) (string, error) {
	value, ok := t.entries[key]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

// Put stores value under key. Overwriting never fails; a new key fails with ErrFull at capacity.
func (t *Table) Put(key, value string) error {
	if _, exists := t.entries[key]; !exists && t.Len() == t.capacity {
		return ErrFull
	}
	t.entries[key] = value
	return nil
}

// Erase removes key, or returns ErrNotFound.
func (t *Table) Erase(key string) error {
	if _, ok := t.entries[key]; !ok {
		return ErrNotFound
	}
	delete(t.entries, key)
	return nil
}

// Len returns the number of keys held.
func (t *Table) Len() int { return len(t.entries) }

// Cap returns the most keys the table can hold.
func (t *Table) Cap() int { return t.capacity }
