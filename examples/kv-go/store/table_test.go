package store_test

import (
	"errors"
	"testing"

	"example.com/kv/store"
)

type op int

const (
	find op = iota
	put
	erase
)

func TestTable(t *testing.T) {
	tests := []struct {
		name     string
		filled   []string // keys present before the operation
		op       op
		key      string
		wantErr  error
		wantSize int
	}{
		{"find missing", nil, find, "a", store.ErrNotFound, 0},
		{"find present", []string{"a"}, find, "a", nil, 1},
		{"put new", nil, put, "a", nil, 1},
		{"overwrite keeps size", []string{"a"}, put, "a", nil, 1},
		{"full rejects a new key", []string{"a", "b"}, put, "c", store.ErrFull, 2},
		{"full still overwrites", []string{"a", "b"}, put, "a", nil, 2},
		{"erase missing", nil, erase, "a", store.ErrNotFound, 0},
		{"erase frees a slot", []string{"a"}, erase, "a", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := filled(t, tt.filled)
			err := run(table, tt.op, tt.key)
			if !errors.Is(err, tt.wantErr) || table.Len() != tt.wantSize || table.Len() > table.Cap() {
				t.Errorf("err %v, size %d; want %v, %d", err, table.Len(), tt.wantErr, tt.wantSize)
			}
		})
	}
}

func filled(t *testing.T, keys []string) *store.Table {
	t.Helper()
	table := store.New(2)
	for _, k := range keys {
		if err := table.Put(k, "x"); err != nil {
			t.Fatalf("fill %q: %v", k, err)
		}
	}
	return table
}

func run(table *store.Table, o op, key string) error {
	switch o {
	case find:
		_, err := table.Find(key)
		return err
	case put:
		return table.Put(key, "y")
	case erase:
		return table.Erase(key)
	default:
		panic("unknown op")
	}
}

func TestNewRejectsNegativeCapacity(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("New(-1) did not panic")
		}
	}()
	store.New(-1)
}
