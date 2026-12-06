// Command kv answers SET, GET and DEL lines from stdin, one reply per line on stdout.
// It is the only package that does I/O.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"example.com/kv/codec"
	"example.com/kv/session"
	"example.com/kv/store"
)

const (
	tableCapacity = 1024
	maxLine       = 64 << 10 // bytes in one request line; a longer line ends the session with an error
)

func main() {
	if err := serve(os.Stdin, os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "kv:", err) // nothing left to report a failed write to
		os.Exit(1)
	}
}

func serve(in io.Reader, out io.Writer) error {
	table := store.New(tableCapacity)
	lines := bufio.NewScanner(in)
	lines.Buffer(make([]byte, 0, 4096), maxLine+1) // +1: the scanner counts the newline
	for lines.Scan() {
		reply := session.Respond(table, lines.Text())
		if _, err := fmt.Fprintln(out, codec.Format(reply)); err != nil {
			return err
		}
	}
	return lines.Err()
}
