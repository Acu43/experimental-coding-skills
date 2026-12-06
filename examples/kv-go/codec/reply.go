package codec

import "fmt"

// Status is the outcome of a request, in the protocol's words.
type Status int

// The protocol's statuses.
const (
	OK Status = iota
	NotFound
	Full
	BadRequest
)

// String returns the status as it appears on the wire.
func (s Status) String() string {
	switch s {
	case OK:
		return "OK"
	case NotFound:
		return "NOT_FOUND"
	case Full:
		return "FULL"
	case BadRequest:
		return "BAD_REQUEST"
	default:
		return fmt.Sprintf("Status(%d)", int(s))
	}
}

// Reply is a status and an optional body. A plain record.
type Reply struct {
	Status Status
	Body   string
}

// Format returns the wire text of a reply: "OK", "OK <body>", "NOT_FOUND", "FULL" or "BAD_REQUEST".
func Format(r Reply) string {
	if r.Body == "" {
		return r.Status.String()
	}
	return r.Status.String() + " " + r.Body
}
